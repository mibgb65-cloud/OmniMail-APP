package services

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func writeTestFile(path, text string) error {
	return os.WriteFile(path, []byte(text), 0o600)
}

func writeTestPNG(path string) error {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
