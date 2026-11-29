package audio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
)

var ErrReadOnly = errors.New("this audio format is read-only")
var ErrPayloadChanged = errors.New("encoded audio payload changed")

const maxSnapshotMetadata = 64 * 1024 * 1024

type segment struct {
	offset, length int64
	payload        bool
}

type SnapshotPart struct {
	Data          []byte `json:"data,omitempty"`
	PayloadLength int64  `json:"payloadLength,omitempty"`
}

type Snapshot struct {
	Format string            `json:"format"`
	Parts  []SnapshotPart    `json:"parts"`
	Digest [sha256.Size]byte `json:"digest"`
}

func Writable(format string) bool {
	return format == "MP3" || format == "FLAC" || format == "M4A" || format == "WAV"
}

func ReadSnapshot(ctx context.Context, file *os.File) (Snapshot, error) {
	format := FormatForPath(file.Name())
	segments, err := layout(file, format)
	if err != nil {
		return Snapshot{}, err
	}
	result := Snapshot{Format: format}
	result.Digest, err = encodedDigest(ctx, file, segments)
	if err != nil {
		return Snapshot{}, err
	}
	var remaining int64 = maxSnapshotMetadata
	for _, part := range segments {
		if err := ctx.Err(); err != nil {
			return Snapshot{}, err
		}
		if part.payload {
			result.Parts = append(result.Parts, SnapshotPart{PayloadLength: part.length})
			continue
		}
		remaining -= part.length
		if remaining < 0 {
			return Snapshot{}, errors.New("audio metadata exceeds the per-file snapshot limit")
		}
		data := make([]byte, part.length)
		if _, err = file.ReadAt(data, part.offset); err != nil {
			return Snapshot{}, err
		}
		result.Parts = append(result.Parts, SnapshotPart{Data: data})
	}
	return result, nil
}

func Restore(ctx context.Context, source, temp *os.File, snapshot Snapshot) error {
	segments, err := layout(source, snapshot.Format)
	if err != nil {
		return err
	}
	digest, err := encodedDigest(ctx, source, segments)
	if err != nil {
		return err
	}
	if digest != snapshot.Digest {
		return ErrPayloadChanged
	}
	payloads := make([]segment, 0, len(segments))
	for _, part := range segments {
		if part.payload {
			payloads = append(payloads, part)
		}
	}
	if err = resetFile(temp); err != nil {
		return err
	}
	for _, part := range snapshot.Parts {
		if err = ctx.Err(); err != nil {
			return err
		}
		if part.PayloadLength == 0 {
			if _, err = temp.Write(part.Data); err != nil {
				return err
			}
			continue
		}
		if len(payloads) == 0 || payloads[0].length != part.PayloadLength {
			return ErrPayloadChanged
		}
		p := payloads[0]
		payloads = payloads[1:]
		if err = copySection(ctx, temp, source, p.offset, p.length); err != nil {
			return err
		}
	}
	if len(payloads) != 0 {
		return ErrPayloadChanged
	}
	restored, err := layout(temp, snapshot.Format)
	if err != nil {
		return err
	}
	value, err := encodedDigest(ctx, temp, restored)
	if err == nil && value != snapshot.Digest {
		return ErrPayloadChanged
	}
	return err
}

func layout(file *os.File, format string) ([]segment, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	size := info.Size()
	switch format {
	case "MP3":
		start, err := id3Offset(file, size)
		if err != nil {
			return nil, err
		}
		end := size
		if size-start > 128 {
			var tag [3]byte
			if _, err = file.ReadAt(tag[:], size-128); err != nil {
				return nil, err
			}
			if string(tag[:]) == "TAG" {
				end -= 128
			}
		}
		if start >= end {
			return nil, ErrPayloadChanged
		}
		return []segment{{0, start, false}, {start, end - start, true}, {end, size - end, false}}, nil
	case "FLAC":
		start, err := id3Offset(file, size)
		if err != nil {
			return nil, err
		}
		var header [4]byte
		if _, err = file.ReadAt(header[:], start); err != nil || string(header[:]) != "fLaC" {
			return nil, ErrPayloadChanged
		}
		pos := start + 4
		for pos+4 < size {
			if _, err = file.ReadAt(header[:], pos); err != nil {
				return nil, err
			}
			length := int64(header[1])<<16 | int64(header[2])<<8 | int64(header[3])
			pos += 4 + length
			if header[0]&0x80 != 0 && pos < size {
				return []segment{{0, pos, false}, {pos, size - pos, true}}, nil
			}
		}
		return nil, ErrPayloadChanged
	case "M4A":
		return mp4Layout(file, size)
	case "WAV":
		chunks, err := readWAVChunks(file, size)
		if err != nil {
			return nil, err
		}
		return wavLayout(chunks), nil
	default:
		return nil, ErrReadOnly
	}
}

func id3Offset(file *os.File, size int64) (int64, error) {
	var header [10]byte
	if _, err := file.ReadAt(header[:], 0); err != nil {
		return 0, err
	}
	if !bytes.Equal(header[:3], []byte("ID3")) {
		return 0, nil
	}
	var length int64
	for _, octet := range header[6:] {
		if octet >= 128 {
			return 0, ErrPayloadChanged
		}
		length = length<<7 | int64(octet)
	}
	length += 10
	if header[3] == 4 && header[5]&0x10 != 0 {
		length += 10
	}
	if length >= size {
		return 0, ErrPayloadChanged
	}
	return length, nil
}

func mp4Layout(file *os.File, size int64) ([]segment, error) {
	var result []segment
	audio := false
	for start := int64(0); start < size; {
		if len(result) > 8192 {
			return nil, ErrPayloadChanged
		}
		var header [16]byte
		if _, err := file.ReadAt(header[:8], start); err != nil {
			return nil, err
		}
		length := int64(binary.BigEndian.Uint32(header[:4]))
		headerSize := int64(8)
		if length == 1 {
			if _, err := file.ReadAt(header[8:], start+8); err != nil {
				return nil, err
			}
			length = int64(binary.BigEndian.Uint64(header[8:]))
			headerSize = 16
		} else if length == 0 {
			length = size - start
		}
		if length < headerSize || length > size-start {
			return nil, ErrPayloadChanged
		}
		if string(header[4:8]) == "mdat" && length > headerSize {
			result = append(result, segment{start, headerSize, false}, segment{start + headerSize, length - headerSize, true})
			audio = true
		} else {
			result = append(result, segment{start, length, false})
		}
		start += length
	}
	if !audio {
		return nil, ErrPayloadChanged
	}
	return result, nil
}

func encodedDigest(ctx context.Context, file *os.File, segments []segment) ([sha256.Size]byte, error) {
	var result [sha256.Size]byte
	hash := sha256.New()
	for _, part := range segments {
		if !part.payload {
			continue
		}
		var span [8]byte
		binary.BigEndian.PutUint64(span[:], uint64(part.length))
		hash.Write(span[:])
		if err := copySection(ctx, hash, file, part.offset, part.length); err != nil {
			return result, err
		}
	}
	copy(result[:], hash.Sum(nil))
	return result, nil
}

type checkedReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r checkedReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(data)
}

func copySection(ctx context.Context, dest io.Writer, source *os.File, offset, length int64) error {
	n, err := io.Copy(dest, checkedReader{ctx, io.NewSectionReader(source, offset, length)})
	if err == nil && n != length {
		return io.ErrUnexpectedEOF
	}
	return err
}

func resetFile(file *os.File) error {
	if err := file.Truncate(0); err != nil {
		return err
	}
	_, err := file.Seek(0, io.SeekStart)
	return err
}
