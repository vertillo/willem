package audio

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/tommyo123/mtag"
	_ "golang.org/x/image/webp"
)

const MaxArtworkBytes = 5 * 1024 * 1024

type Artwork struct {
	MIME          string
	Width, Height int
	Data          []byte
}

func ValidateArtwork(data []byte) (Artwork, error) {
	if len(data) == 0 || len(data) > MaxArtworkBytes {
		return Artwork{}, errors.New("choose an image up to 5 MiB")
	}
	size, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || size.Width < 1 || size.Height < 1 || size.Width > 4096 || size.Height > 4096 {
		return Artwork{}, errors.New("choose a PNG, JPEG or WebP image up to 4096 pixels per side")
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return Artwork{}, errors.New("the cover image could not be decoded")
	}
	return Artwork{MIME: "image/" + kind, Width: size.Width, Height: size.Height, Data: data}, nil
}

func EmbeddedArtwork(file *os.File) (Artwork, error) {
	info, err := file.Stat()
	if err != nil {
		return Artwork{}, err
	}
	parsed, err := mtag.OpenSource(file, info.Size())
	if err != nil {
		return Artwork{}, err
	}
	defer parsed.Close()
	summaries := parsed.ImageSummaries()
	if len(summaries) == 0 || summaries[0].Size > MaxArtworkBytes {
		return Artwork{}, errors.New("no supported embedded cover")
	}
	images := parsed.Images()
	if len(images) == 0 {
		return Artwork{}, errors.New("no supported embedded cover")
	}
	for _, image := range images {
		if image.Type == mtag.PictureCoverFront {
			return ValidateArtwork(image.Data)
		}
	}
	return ValidateArtwork(images[0].Data)
}
