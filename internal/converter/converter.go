// Package converter provides image-to-WebP conversion functionality.
package converter

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/chai2010/webp"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
)

// ToWebP converts image data from any supported format (JPEG, PNG, GIF, BMP, TIFF)
// to WebP format with the given quality (1-100) and lossless setting.
func ToWebP(data []byte, quality int, lossless bool) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("unsupported or corrupted image: %w", err)
	}

	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, &webp.Options{
		Lossless: lossless,
		Quality:  float32(quality),
	}); err != nil {
		return nil, fmt.Errorf("webp encoding failed: %w", err)
	}

	return buf.Bytes(), nil
}
