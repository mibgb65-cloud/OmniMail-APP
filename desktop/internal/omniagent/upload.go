package omniagent

import (
	"context"
	"encoding/base64"
	"strings"

	"omnimail/internal/agentupload"
	"omnimail/internal/ai"
)

func validateUploadLimits(sources []Source) error {
	files, images := 0, 0
	for _, src := range sources {
		if src.Kind != "upload" {
			continue
		}
		files++
		if strings.HasPrefix(src.Mime, "image/") {
			images++
		}
	}
	return agentupload.ValidateLimits(files, images)
}

func (rt Runtime) uploadText(ctx context.Context, src Source) (string, error) {
	text, err := agentupload.ReadText(ctx, rt.Session.ProfileDir, src.ID, src.Version, src.Name, src.Mime)
	if err != nil {
		return "", ErrScope
	}
	return text, nil
}

func (rt Runtime) uploadImage(ctx context.Context, src Source) (ai.AgentImage, error) {
	img, err := agentupload.ReadImage(ctx, rt.Session.ProfileDir, src.ID, src.Version)
	if err != nil {
		return ai.AgentImage{}, ErrScope
	}
	return ai.AgentImage{MimeType: img.MimeType, Data: base64.StdEncoding.EncodeToString(img.Data)}, nil
}

// 文本模式直接附带用户明确选择的图片；工具模式须先经过 read_selected_mail 授权。
func (rt Runtime) requestImages(ctx context.Context, r *Run) ([]ai.AgentImage, error) {
	var images []ai.AgentImage
	for i, src := range r.Sources {
		if src.Kind != "upload" || !strings.HasPrefix(src.Mime, "image/") || i >= len(r.Progress.Sources) {
			continue
		}
		ref := r.Progress.Sources[i].Ref
		if r.Progress.Mode != "text" && !r.readRef(ref) {
			continue
		}
		image, err := rt.uploadImage(ctx, src)
		if err != nil {
			return nil, ErrScope
		}
		images = append(images, image)
	}
	return images, nil
}
