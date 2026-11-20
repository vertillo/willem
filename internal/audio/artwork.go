package audio

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"os"

	"github.com/tommyo123/mtag"
	imagedraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	MaxArtworkBytes        = 5 * 1024 * 1024
	MaxArtworkSide         = 4096
	MaxDisplayArtworkBytes = 20 * 1024 * 1024
	MaxDisplayArtworkSide  = 8192
)

type Artwork struct {
	MIME          string
	Width, Height int
	Data          []byte
}

func ValidateArtwork(data []byte) (Artwork, error) {
	if len(data) == 0 || len(data) > MaxArtworkBytes {
		return Artwork{}, errors.New("choose an image up to 5 MiB")
	}
	art, err := DisplayArtwork(data)
	if err != nil || art.Width > MaxArtworkSide || art.Height > MaxArtworkSide {
		return Artwork{}, errors.New("choose a PNG, JPEG or WebP image up to 4096 pixels per side")
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return Artwork{}, errors.New("the cover image could not be decoded")
	}
	return art, nil
}

func DisplayArtwork(data []byte) (Artwork, error) {
	if len(data) == 0 || len(data) > MaxDisplayArtworkBytes {
		return Artwork{}, errors.New("cover exceeds the display size limit")
	}
	size, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || size.Width < 1 || size.Height < 1 || size.Width > MaxDisplayArtworkSide || size.Height > MaxDisplayArtworkSide {
		return Artwork{}, errors.New("unsupported cover image")
	}
	return Artwork{MIME: "image/" + kind, Width: size.Width, Height: size.Height, Data: data}, nil
}

func LimitDownloadedArtwork(data []byte, maxSide, maxBytes int) ([]byte, error) {
	if maxSide < 1 || maxSide > MaxArtworkSide || maxBytes < 1024 || maxBytes > MaxArtworkBytes {
		return nil, errors.New("invalid downloaded cover limits")
	}
	art, err := DisplayArtwork(data)
	if err != nil {
		return nil, err
	}
	if max(art.Width, art.Height) <= maxSide && len(data) <= maxBytes {
		return data, nil
	}
	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	longest := max(art.Width, art.Height)
	for side := min(longest, maxSide); ; side = max(1, side*3/4) {
		width, height := max(1, art.Width*side/longest), max(1, art.Height*side/longest)
		output := image.NewRGBA(image.Rect(0, 0, width, height))
		draw.Draw(output, output.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
		imagedraw.ApproxBiLinear.Scale(output, output.Bounds(), source, source.Bounds(), draw.Over, nil)
		for _, quality := range []int{90, 75, 60, 45} {
			var encoded bytes.Buffer
			if err = jpeg.Encode(&encoded, output, &jpeg.Options{Quality: quality}); err != nil {
				return nil, err
			}
			if encoded.Len() <= maxBytes {
				return encoded.Bytes(), nil
			}
		}
		if side == 1 {
			return nil, errors.New("cover exceeds the download limit")
		}
	}
}

func EmbeddedArtwork(file *os.File) (Artwork, error) {
	info, err := file.Stat()
	if err != nil {
		return Artwork{}, err
	}
	parsed, err := mtag.OpenSource(file, info.Size(), mtag.WithAudioPropertiesStyle(mtag.AudioPropertiesFast))
	if err != nil {
		return Artwork{}, err
	}
	defer parsed.Close()
	summaries := parsed.ImageSummaries()
	if len(summaries) == 0 {
		return Artwork{}, errors.New("no supported embedded cover")
	}
	var total int64
	for _, summary := range summaries {
		total += int64(summary.Size)
		if total > MaxDisplayArtworkBytes {
			return Artwork{}, errors.New("embedded artwork exceeds the display size limit")
		}
	}
	images := parsed.Images()
	if len(images) == 0 {
		return Artwork{}, errors.New("no supported embedded cover")
	}
	for _, image := range images {
		if image.Type == mtag.PictureCoverFront {
			return DisplayArtwork(image.Data)
		}
	}
	return DisplayArtwork(images[0].Data)
}
