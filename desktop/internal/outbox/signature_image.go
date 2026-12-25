package outbox

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"omnimail/internal/profilemgr"
)

var ErrInvalidSignatureImage = errors.New("无效或不支持的签名图片")

// 签名可被多封邮件共用，使用独立的 simg 引用，不绑定某一封草稿的删除周期。
func SaveSignatureImage(sess *profilemgr.Session, data []byte) (DraftInlineImageDTO, error) {
	if len(data) == 0 || len(data) > MaxInlineImageBytes {
		return DraftInlineImageDTO{}, ErrInvalidSignatureImage
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	mt := "image/" + format
	ext, supported := allowedImageMimes[mt]
	if err != nil || !supported || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 40_000_000/cfg.Height {
		return DraftInlineImageDTO{}, ErrInvalidSignatureImage
	}
	// 仅通过图片头校验的截断文件无法显示。验证解码后仍保存未经重编码的原始字节。
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return DraftInlineImageDTO{}, ErrInvalidSignatureImage
	}
	return persistInlineImage(sess, "", "simg", "signature"+ext, mt, data)
}
