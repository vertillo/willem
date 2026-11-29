package audio

import (
	"context"
	"encoding/binary"
	"maps"
	"math"
	"os"
	"strings"

	"github.com/tommyo123/mtag"
)

type wavChunk struct {
	kind         string
	offset, size int64
}

func (c wavChunk) length() int64 { return 8 + c.size + c.size%2 }
func (c wavChunk) isID3() bool   { return strings.EqualFold(c.kind, "id3 ") }

func readWAVChunks(file *os.File, size int64) ([]wavChunk, error) {
	var header [12]byte
	if _, err := file.ReadAt(header[:], 0); err != nil {
		return nil, ErrPayloadChanged
	}
	if string(header[:4]) != "RIFF" || string(header[8:]) != "WAVE" {
		// shortcut: RF64, BW64 and Wave64 stay read-only until their size and undo rules are supported.
		return nil, ErrReadOnly
	}
	if int64(binary.LittleEndian.Uint32(header[4:8]))+8 != size {
		return nil, ErrPayloadChanged
	}
	var chunks []wavChunk
	var format, audio, tag bool
	for offset := int64(len(header)); offset < size; {
		if len(chunks) >= 8192 {
			return nil, ErrPayloadChanged
		}
		if _, err := file.ReadAt(header[:8], offset); err != nil {
			return nil, ErrPayloadChanged
		}
		chunk := wavChunk{string(header[:4]), offset, int64(binary.LittleEndian.Uint32(header[4:8]))}
		if chunk.length() > size-offset {
			return nil, ErrPayloadChanged
		}
		switch {
		case chunk.kind == "fmt ":
			if format || chunk.size < 16 {
				return nil, ErrPayloadChanged
			}
			format = true
		case chunk.kind == "data":
			audio = audio || chunk.size > 0
		case chunk.isID3():
			if tag || chunk.size < 10 || chunk.size > maxSnapshotMetadata {
				return nil, ErrPayloadChanged
			}
			tag = true
		}
		chunks = append(chunks, chunk)
		offset += chunk.length()
	}
	if !format || !audio {
		return nil, ErrPayloadChanged
	}
	if wavMetadataSize(chunks) > maxSnapshotMetadata {
		return nil, ErrReadOnly
	}
	return chunks, nil
}

func wavMetadataSize(chunks []wavChunk) int64 {
	size := int64(12)
	for _, chunk := range chunks {
		size += chunk.length()
		if chunk.kind == "data" {
			size -= chunk.size
		}
	}
	return size
}

func wavLayout(chunks []wavChunk) []segment {
	// Keep chunk headers and pad bytes in the undo snapshot, outside the audio digest.
	parts := []segment{{0, 12, false}}
	for _, chunk := range chunks {
		if chunk.kind != "data" || chunk.size == 0 {
			parts = append(parts, segment{chunk.offset, chunk.length(), false})
			continue
		}
		parts = append(parts, segment{chunk.offset, 8, false}, segment{chunk.offset + 8, chunk.size, true})
		if chunk.size%2 != 0 {
			parts = append(parts, segment{chunk.offset + 8 + chunk.size, 1, false})
		}
	}
	return parts
}

func rewriteWAV(ctx context.Context, source, temp *os.File, edit Edit) error {
	info, err := source.Stat()
	if err != nil {
		return err
	}
	chunks, err := readWAVChunks(source, info.Size())
	if err != nil {
		return err
	}
	before, err := encodedDigest(ctx, source, wavLayout(chunks))
	if err != nil {
		return err
	}
	parsed, err := mtag.OpenSource(source, info.Size(), mtag.WithAudioPropertiesStyle(mtag.AudioPropertiesFast))
	if err != nil {
		return err
	}
	defer parsed.Close()
	tagChunk := wavChunk{kind: "id3 "}
	newSize := info.Size()
	for _, chunk := range chunks {
		if chunk.isID3() {
			if parsed.ID3v2() == nil {
				return ErrPayloadChanged
			}
			tagChunk = chunk
			newSize -= chunk.length()
			break
		}
	}
	if parsed.ID3v2() == nil {
		// Promote the existing display values before ID3 takes precedence over RIFF INFO.
		values := metadataTags(parsed)
		if len(cell(edit.Set["date"])) >= 4 {
			delete(values, "year")
		}
		maps.Copy(values, edit.Set)
		edit.Set = values
		parsed.SetTitle(parsed.Title())
	}
	if err := applyEdit(parsed, edit); err != nil {
		return err
	}
	embedded := parsed.ID3v2()
	if embedded == nil {
		return ErrPayloadChanged
	}
	tag, err := embedded.Encode(0)
	if err != nil {
		return err
	}
	tagChunk.size = int64(len(tag))
	newSize += tagChunk.length()
	if newSize-8 > math.MaxUint32 || wavMetadataSize(chunks)+newSize-info.Size() > maxSnapshotMetadata {
		return ErrReadOnly
	}
	if err := resetFile(temp); err != nil {
		return err
	}
	var header [12]byte
	copy(header[:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], uint32(newSize-8))
	copy(header[8:], "WAVE")
	if _, err := temp.Write(header[:]); err != nil {
		return err
	}
	// mtag also updates LIST INFO and normalizes padding on save. Write just its ID3 tag.
	for _, chunk := range chunks {
		if chunk.isID3() {
			err = writeWAVTag(temp, tagChunk.kind, tag)
		} else {
			err = copySection(ctx, temp, source, chunk.offset, chunk.length())
		}
		if err != nil {
			return err
		}
	}
	if tagChunk.offset == 0 {
		if err := writeWAVTag(temp, tagChunk.kind, tag); err != nil {
			return err
		}
	}
	return verifyPayload(ctx, temp, "WAV", before)
}

func writeWAVTag(file *os.File, kind string, tag []byte) error {
	var header [8]byte
	copy(header[:4], kind)
	binary.LittleEndian.PutUint32(header[4:], uint32(len(tag)))
	if _, err := file.Write(header[:]); err != nil {
		return err
	}
	if _, err := file.Write(tag); err != nil {
		return err
	}
	if len(tag)%2 != 0 {
		_, err := file.Write([]byte{0})
		return err
	}
	return nil
}
