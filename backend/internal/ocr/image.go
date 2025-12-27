package ocr

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
)

// imageToBytes converts an image to PNG bytes
func imageToBytes(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}
	return buf.Bytes(), nil
}
