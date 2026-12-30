package vision

import (
	"bytes"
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

type Region struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Image struct {
	MimeType, Data                string
	OriginalWidth, OriginalHeight int
	RenderedWidth, RenderedHeight int
}

// Render 统一缩放与编码本地图片，供模型视觉输入和 MCP 图片读取复用。
func Render(src io.ReadSeeker, region *Region, maxDim int) (Image, error) {
	var out Image
	config, _, err := image.DecodeConfig(src)
	if err != nil {
		return out, errors.New("无法识别图片格式，请直接读取原文件")
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return out, errors.New("图片像素过多，请直接读取原文件")
	}
	sourceRect := image.Rect(0, 0, config.Width, config.Height)
	if region != nil {
		if region.X < 0 || region.Y < 0 || region.Width <= 0 || region.Height <= 0 || region.Width > config.Width || region.Height > config.Height || region.X > config.Width-region.Width || region.Y > config.Height-region.Height {
			return out, errors.New("图片区域超出原始尺寸")
		}
		sourceRect = image.Rect(region.X, region.Y, region.X+region.Width, region.Y+region.Height)
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return out, err
	}
	picture, _, err := image.Decode(src)
	if err != nil {
		return out, err
	}
	if maxDim <= 0 {
		maxDim = 2048
	}
	width, height := sourceRect.Dx(), sourceRect.Dy()
	if width > maxDim || height > maxDim {
		if width >= height {
			height = max(1, height*maxDim/width)
			width = maxDim
		} else {
			width = max(1, width*maxDim/height)
			height = maxDim
		}
	}
	rendered := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.Draw(rendered, rendered.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(rendered, rendered.Bounds(), picture, sourceRect.Add(picture.Bounds().Min), draw.Over, nil)
	var encoded bytes.Buffer
	mediaType := "image/png"
	if err := png.Encode(&encoded, rendered); err != nil {
		return out, err
	}
	if encoded.Len() > 4<<20 {
		encoded.Reset()
		mediaType = "image/jpeg"
		if err := jpeg.Encode(&encoded, rendered, &jpeg.Options{Quality: 90}); err != nil {
			return out, err
		}
	}
	return Image{
		MimeType: mediaType, Data: base64.StdEncoding.EncodeToString(encoded.Bytes()),
		OriginalWidth: config.Width, OriginalHeight: config.Height,
		RenderedWidth: width, RenderedHeight: height,
	}, nil
}
