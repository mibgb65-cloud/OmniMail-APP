package mailproto

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
	"golang.org/x/net/html"
)

// 给超宽内嵌图补充兼容桌面邮件客户端的像素宽度。只解析图片头，原图仍可另存。
func fitInlineImages(body string, images []InlineImage) string {
	large := make(map[string]bool)
	for _, img := range images {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err == nil && cfg.Width > 640 {
			large["cid:"+strings.Trim(img.ContentID, "<>")] = true
		}
	}
	if len(large) == 0 {
		return body
	}
	var out strings.Builder
	z := html.NewTokenizer(strings.NewReader(body))
	quotes, signatureDepth := 0, 0
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			out.Write(z.Raw())
			return out.String()
		}
		if kind != html.StartTagToken && kind != html.EndTagToken && kind != html.SelfClosingTagToken {
			out.Write(z.Raw())
			continue
		}
		raw := string(z.Raw())
		token := z.Token()
		if token.Data == "blockquote" {
			if kind == html.StartTagToken {
				quotes++
			} else if kind == html.EndTagToken && quotes > 0 {
				quotes--
			}
		}
		if token.Data == "div" {
			if kind == html.StartTagToken && (signatureDepth > 0 || isSignatureBlock(token.Attr)) {
				signatureDepth++
			} else if kind == html.EndTagToken && signatureDepth > 0 {
				signatureDepth--
			}
		}
		if quotes == 0 && signatureDepth == 0 && token.Data == "img" && kind != html.EndTagToken && needsImageWidth(token.Attr, large) {
			token.Attr = append(token.Attr, html.Attribute{Key: "width", Val: "640"})
			out.WriteString(token.String())
		} else {
			out.WriteString(raw)
		}
	}
}

func isSignatureBlock(attrs []html.Attribute) bool {
	for _, attr := range attrs {
		if attr.Key == "data-omnimail-signature" && attr.Val == "1" {
			return true
		}
	}
	return false
}

func needsImageWidth(attrs []html.Attribute, large map[string]bool) bool {
	eligible := false
	for _, attr := range attrs {
		switch attr.Key {
		case "src":
			eligible = large[attr.Val]
		case "height", "width":
			return false
		case "style":
			for _, decl := range strings.Split(attr.Val, ";") {
				key, _, _ := strings.Cut(decl, ":")
				if strings.EqualFold(strings.TrimSpace(key), "width") {
					return false
				}
			}
		}
	}
	return eligible
}
