package mcpserver

import (
	"io"

	"omnimail/internal/vision"
)

type imageRegion = vision.Region

func readMaterialImage(src io.ReadSeeker, region *imageRegion) (mcpContentBlock, map[string]any, error) {
	var block mcpContentBlock
	img, err := vision.Render(src, region, 2048)
	if err != nil {
		return block, nil, err
	}
	details := map[string]any{
		"originalWidth": img.OriginalWidth, "originalHeight": img.OriginalHeight,
		"renderedWidth": img.RenderedWidth, "renderedHeight": img.RenderedHeight,
		"region": region,
	}
	return mcpContentBlock{Type: "image", MimeType: img.MimeType, Data: img.Data}, details, nil
}
