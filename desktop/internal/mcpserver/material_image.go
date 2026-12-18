package mcpserver

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

type contextFileReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *contextFileReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

type imageRegion struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

func readMaterialImage(src io.ReadSeeker, region *imageRegion) (mcpContentBlock, map[string]any, error) {
	var block mcpContentBlock
	config, _, err := image.DecodeConfig(src)
	if err != nil {
		return block, nil, errors.New("无法识别图片格式，请使用原文件读取工具")
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return block, nil, errors.New("图片像素过多，请使用原文件读取工具")
	}
	sourceRect := image.Rect(0, 0, config.Width, config.Height)
	if region != nil {
		if region.X < 0 || region.Y < 0 || region.Width <= 0 || region.Height <= 0 || region.Width > config.Width || region.Height > config.Height || region.X > config.Width-region.Width || region.Y > config.Height-region.Height {
			return block, nil, errors.New("图片区域超出原始尺寸")
		}
		sourceRect = image.Rect(region.X, region.Y, region.X+region.Width, region.Y+region.Height)
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return block, nil, err
	}
	picture, _, err := image.Decode(src)
	if err != nil {
		return block, nil, err
	}
	width, height := sourceRect.Dx(), sourceRect.Dy()
	if width > 2048 || height > 2048 {
		if width >= height {
			height = max(1, height*2048/width)
			width = 2048
		} else {
			width = max(1, width*2048/height)
			height = 2048
		}
	}
	rendered := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.Draw(rendered, rendered.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(rendered, rendered.Bounds(), picture, sourceRect.Add(picture.Bounds().Min), draw.Over, nil)
	var encoded bytes.Buffer
	mediaType := "image/png"
	if err := png.Encode(&encoded, rendered); err != nil {
		return block, nil, err
	}
	if encoded.Len() > 4<<20 {
		encoded.Reset()
		mediaType = "image/jpeg"
		if err := jpeg.Encode(&encoded, rendered, &jpeg.Options{Quality: 90}); err != nil {
			return block, nil, err
		}
	}
	details := map[string]any{"originalWidth": config.Width, "originalHeight": config.Height, "renderedWidth": width, "renderedHeight": height, "region": region}
	return mcpContentBlock{Type: "image", MimeType: mediaType, Data: base64.StdEncoding.EncodeToString(encoded.Bytes())}, details, nil
}
