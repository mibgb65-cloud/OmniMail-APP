package main

import (
	"bytes"
	"encoding/xml"
	"io"
	"mime"
	"net/http"
	"strings"
)

const maxSafeRemoteSVGBytes = 1 << 20

// sniffRasterImageMagic 按二进制魔数识别常见栅格图片格式，不依赖上游 Content-Type，也不被 EXIF/XMP 元数据误伤。
func sniffRasterImageMagic(sample []byte) string {
	if len(sample) >= 8 && bytes.Equal(sample[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		return "image/png"
	}
	if len(sample) >= 3 && sample[0] == 0xff && sample[1] == 0xd8 && sample[2] == 0xff {
		return "image/jpeg"
	}
	if len(sample) >= 6 && (bytes.HasPrefix(sample, []byte("GIF87a")) || bytes.HasPrefix(sample, []byte("GIF89a"))) {
		return "image/gif"
	}
	if len(sample) >= 12 && bytes.Equal(sample[:4], []byte("RIFF")) && bytes.Equal(sample[8:12], []byte("WEBP")) {
		return "image/webp"
	}
	if len(sample) >= 2 && sample[0] == 'B' && sample[1] == 'M' {
		return "image/bmp"
	}
	if len(sample) >= 4 && ((sample[0] == 0x00 && sample[1] == 0x00 && (sample[2] == 0x01 || sample[2] == 0x02) && sample[3] == 0x00) ||
		(sample[0] == 'I' && sample[1] == 'I' && sample[2] == 0x2a && sample[3] == 0x00) ||
		(sample[0] == 'M' && sample[1] == 'M' && sample[2] == 0x00 && sample[3] == 0x2a)) {
		if sample[0] == 0x00 {
			return "image/x-icon"
		}
		return "image/tiff"
	}
	if len(sample) >= 12 && bytes.Equal(sample[4:8], []byte("ftyp")) {
		brand := string(sample[8:12])
		if brand == "avif" || brand == "avis" || brand == "mif1" || brand == "msf1" {
			return "image/avif"
		}
	}
	return ""
}

func resolveSafeRasterImageContentType(declared string, sample []byte) (string, bool) {
	if len(sample) == 0 {
		return "", false
	}
	if magic := sniffRasterImageMagic(sample); magic != "" {
		return magic, true
	}
	sniffed := strings.ToLower(strings.TrimSpace(http.DetectContentType(sample)))
	if strings.Contains(sniffed, "html") || strings.Contains(sniffed, "xml") || strings.Contains(sniffed, "script") {
		return "", false
	}
	if isLikelySVGPayload(declared, sample) {
		return "", false
	}
	mediaType, _, _ := mime.ParseMediaType(strings.TrimSpace(declared))
	mediaType = strings.ToLower(mediaType)
	if strings.Contains(mediaType, "svg") || strings.Contains(mediaType, "html") || strings.Contains(mediaType, "xml") {
		return "", false
	}
	switch mediaType {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/avif", "image/bmp", "image/x-icon", "image/vnd.microsoft.icon", "image/apng", "image/tiff":
		return mediaType, true
	case "image/jpg", "image/pjpeg":
		return "image/jpeg", true
	case "image/x-png":
		return "image/png", true
	}
	if strings.HasPrefix(sniffed, "image/") && !strings.Contains(sniffed, "svg") {
		return sniffed, true
	}
	return "", false
}

func isLikelySVGPayload(declared string, sample []byte) bool {
	mediaType, _, _ := mime.ParseMediaType(strings.TrimSpace(declared))
	if strings.Contains(strings.ToLower(mediaType), "svg") {
		return true
	}
	trimmed := strings.ToLower(strings.TrimSpace(string(bytes.TrimPrefix(sample, []byte{0xef, 0xbb, 0xbf}))))
	return strings.HasPrefix(trimmed, "<svg") ||
		(strings.HasPrefix(trimmed, "<?xml") && strings.Contains(trimmed, "<svg")) ||
		(strings.HasPrefix(trimmed, "<!--") && strings.Contains(trimmed, "<svg"))
}

// validateStaticSVG 对 SVG 字节做严格 XML 结构审计，拦截脚本、事件处理器、外部资源、DOCTYPE 与 foreignObject。
func validateStaticSVG(raw []byte) bool {
	if len(raw) == 0 || len(raw) > maxSafeRemoteSVGBytes {
		return false
	}
	data := bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	low := strings.ToLower(string(data))
	if strings.Contains(low, "<!doctype") || strings.Contains(low, "<!entity") || strings.Contains(low, "<script") {
		return false
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	sawRoot := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return sawRoot
		}
		if err != nil {
			return false
		}
		switch t := tok.(type) {
		case xml.Directive:
			return false
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			if !sawRoot {
				if name != "svg" {
					return false
				}
				sawRoot = true
			}
			if isForbiddenSVGElement(name) {
				return false
			}
			for _, attr := range t.Attr {
				if !isSafeSVGAttr(strings.ToLower(attr.Name.Local), attr.Value) {
					return false
				}
			}
		case xml.CharData:
			// style 标签内仍禁止外部 url() 与 @import
			txt := strings.ToLower(string(t))
			if strings.Contains(txt, "@import") || strings.Contains(txt, "javascript:") || strings.Contains(txt, "http://") || strings.Contains(txt, "https://") {
				return false
			}
		}
	}
}

func isForbiddenSVGElement(name string) bool {
	switch name {
	case "script", "foreignobject", "iframe", "object", "embed", "audio", "video", "image", "feimage", "set", "animate", "animatetransform", "animatemotion", "handler":
		return true
	default:
		return false
	}
}

func isSafeSVGAttr(name, val string) bool {
	if strings.HasPrefix(name, "on") {
		return false
	}
	v := strings.ToLower(strings.TrimSpace(val))
	if strings.Contains(v, "javascript:") || strings.Contains(v, "vbscript:") || strings.Contains(v, "data:") ||
		strings.Contains(v, "expression(") || strings.Contains(v, "@import") {
		return false
	}
	if name == "href" || name == "xlink:href" || name == "src" {
		return strings.HasPrefix(v, "#")
	}
	if strings.Contains(v, "url(") && (strings.Contains(v, "http://") || strings.Contains(v, "https://") || strings.Contains(v, "//")) {
		return false
	}
	return true
}
