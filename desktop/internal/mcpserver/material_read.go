package mcpserver

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"path/filepath"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/documentread"
)

type materialInput struct {
	AttachmentID string       `json:"attachmentId"`
	Path         string       `json:"path"`
	Mode         string       `json:"mode"`
	Version      string       `json:"version"`
	ImageRegion  *imageRegion `json:"imageRegion,omitempty"`
	documentread.PageRequest
}

type materialResult struct {
	Data  map[string]any
	Media []mcpContentBlock
}

func parseMaterialInput(raw json.RawMessage) (materialInput, error) {
	var input materialInput
	if json.Unmarshal(raw, &input) != nil || input.Offset < 0 || input.Limit < 0 || input.Limit > 32000 || !validInputText(input.Version, 64) {
		return input, apperr.New(apperr.CodeInvalidInput, "资料读取参数无效")
	}
	if input.Mode == "" {
		input.Mode = "auto"
	}
	switch input.Mode {
	case "auto", "text", "image", "file":
	default:
		return input, apperr.New(apperr.CodeInvalidInput, "未知的资料读取模式")
	}
	return input, nil
}

func readMaterial(gctx *GuardContext, name, mediaType string, source io.ReaderAt, size int64, input materialInput) (materialResult, error) {
	var result materialResult
	if size < 0 {
		return result, apperr.New(apperr.CodeInvalidInput, "资料大小无效")
	}
	ctx := gctx.context()
	file := io.NewSectionReader(source, 0, size)
	hasher := sha256.New()
	if _, err := io.Copy(hasher, &contextFileReader{ctx: ctx, reader: file}); err != nil {
		return result, err
	}
	hash := hex.EncodeToString(hasher.Sum(nil))
	if input.Version != "" && input.Version != hash {
		return result, apperr.New(apperr.CodeInvalidInput, "资料已更新，请从 offset=0 重新读取")
	}
	if mediaType == "" || mediaType == "application/octet-stream" {
		mediaType = mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	}
	result.Data = map[string]any{"name": name, "mimeType": mediaType, "sizeBytes": size, "contentSha256": hash, "offset": input.Offset, "hasMore": false}
	if input.Mode == "file" {
		return materialBytes(result, source, size, input)
	}
	if input.Mode == "image" || (input.Mode == "auto" && strings.HasPrefix(mediaType, "image/")) {
		block, dimensions, err := readMaterialImage(io.NewSectionReader(source, 0, size), input.ImageRegion)
		if err != nil {
			return result, apperr.Wrap(apperr.CodeInvalidInput, "无法解析图片，请使用 file 模式读取原始内容", err)
		}
		result.Data["kind"], result.Data["image"] = "image", dimensions
		result.Media = []mcpContentBlock{block}
		return result, ctx.Err()
	}
	page, err := documentread.ReadProjected(ctx, name, source, size, input.PageRequest, gctx.projectMaterial)
	if errors.Is(err, documentread.ErrUnsupported) && input.Mode == "auto" {
		return materialBytes(result, source, size, input)
	}
	if err != nil {
		return result, apperr.Wrap(apperr.CodeInvalidInput, "无法解析资料，请检查文件格式和密码，或使用 file 模式读取原始内容", err)
	}
	result.Data["kind"], result.Data["format"], result.Data["text"] = "text", page.Format, page.Text
	result.Data["hasMore"], result.Data["nextOffset"] = page.HasMore, page.NextOffset
	if page.Warning != "" {
		result.Data["notice"] = page.Warning
	}
	return result, ctx.Err()
}
