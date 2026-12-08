package security

import (
	"html"
	"regexp"
	"strings"
	"sync"

	"github.com/microcosm-cc/bluemonday"
)

const maxSignatureHTMLBytes = 64 * 1024

var (
	signaturePolicyOnce sync.Once
	signaturePolicy     *bluemonday.Policy

	reSigDangerCSS = regexp.MustCompile(`(?is)(?:expression\s*\(|javascript\s*:|vbscript\s*:|behavior\s*:|-moz-binding\s*:|url\s*\([^)]*\)|@import)`)
	reSigStyleAttr = regexp.MustCompile(`(?is)\bstyle\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	reSigBlockEnd  = regexp.MustCompile(`(?i)</\s*(?:p|div|li|blockquote|pre|h[1-6]|tr)\s*>`)
	reSigBrTag     = regexp.MustCompile(`(?i)<\s*br\s*/?\s*>`)
	reSigHrTag     = regexp.MustCompile(`(?i)<\s*hr\s*/?\s*>`)
	reSigLiOpen    = regexp.MustCompile(`(?i)<\s*li[^>]*>`)
	reSigAnyTag    = regexp.MustCompile(`<[^>]+>`)
	reSigMultiNL   = regexp.MustCompile(`\n{3,}`)

	allowedSignatureCSSProps = map[string]bool{
		"color": true, "background": true, "background-color": true,
		"font-family": true, "font-size": true, "font-weight": true, "font-style": true,
		"text-decoration": true, "text-align": true, "line-height": true, "letter-spacing": true,
		"margin": true, "margin-top": true, "margin-right": true, "margin-bottom": true, "margin-left": true,
		"padding": true, "padding-top": true, "padding-right": true, "padding-bottom": true, "padding-left": true,
		"border": true, "border-top": true, "border-right": true, "border-bottom": true, "border-left": true,
		"border-collapse": true, "border-spacing": true, "border-radius": true,
		"width": true, "max-width": true, "min-width": true, "height": true, "max-height": true,
		"vertical-align": true, "display": true, "white-space": true, "opacity": true,
	}
)

func getSignaturePolicy() *bluemonday.Policy {
	signaturePolicyOnce.Do(func() {
		p := bluemonday.UGCPolicy()
		p.AllowElements("font", "center", "small")
		p.AllowAttrs("color", "face", "size").OnElements("font")
		p.AllowAttrs("style", "align", "valign", "width", "height", "bgcolor", "cellpadding", "cellspacing", "border").Globally()
		p.AllowAttrs("scope", "colspan", "rowspan", "headers").OnElements("th", "td")
		p.AllowAttrs("src", "alt", "title", "width", "height", "data-cid").OnElements("img")
		p.AllowURLSchemes("http", "https", "mailto")
		p.AllowDataURIImages()
		p.AllowRelativeURLs(true)
		p.AddTargetBlankToFullyQualifiedLinks(true)
		p.RequireNoReferrerOnLinks(true)
		signaturePolicy = p
	})
	return signaturePolicy
}

func sanitizeSignatureInlineStyle(raw string) string {
	var safe []string
	for _, decl := range strings.Split(raw, ";") {
		idx := strings.IndexByte(decl, ':')
		if idx <= 0 {
			continue
		}
		prop := strings.ToLower(strings.TrimSpace(decl[:idx]))
		val := strings.TrimSpace(decl[idx+1:])
		if !allowedSignatureCSSProps[prop] || val == "" || reSigDangerCSS.MatchString(val) {
			continue
		}
		if prop == "display" {
			lowVal := strings.ToLower(val)
			if lowVal != "block" && lowVal != "inline" && lowVal != "inline-block" && lowVal != "table" && lowVal != "table-cell" {
				continue
			}
		}
		safe = append(safe, prop+": "+val)
	}
	return strings.Join(safe, "; ")
}

func sanitizeSignatureStyleAttrs(raw string) string {
	return reSigStyleAttr.ReplaceAllStringFunc(raw, func(match string) string {
		m := reSigStyleAttr.FindStringSubmatch(match)
		if len(m) < 3 {
			return ""
		}
		val := m[1]
		if val == "" {
			val = m[2]
		}
		cleaned := sanitizeSignatureInlineStyle(html.UnescapeString(val))
		if cleaned == "" {
			return ""
		}
		return `style="` + html.EscapeString(cleaned) + `"`
	})
}

// SanitizeSignatureHTML 对邮件签名 HTML 做白名单安全清洗：
// 保留表格排版、安全内联样式、安全链接与外链/内嵌图片，剥离脚本、样式块、事件属性与危险 CSS。
func SanitizeSignatureHTML(rawHTML string) string {
	trimmed := strings.TrimSpace(rawHTML)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) > maxSignatureHTMLBytes {
		trimmed = trimmed[:maxSignatureHTMLBytes]
	}
	withoutStyles, _, _ := extractAndSanitizeStyleBlocks(trimmed)
	rewritten := scanImgTags(withoutStyles, func(tag string) string {
		src, mStart, mEnd, ok := extractImgSrcAndCleanTag(tag)
		if !ok {
			return tag
		}
		lower := strings.ToLower(strings.TrimSpace(src))
		switch {
		case strings.HasPrefix(lower, "/omnimail-cid/"):
			return replaceAttrSpan(tag, mStart, mEnd, `src="`+html.EscapeString(strings.TrimSpace(src))+`"`)
		case strings.HasPrefix(lower, "data:"):
			if safeData, safe := normalizeSafeRasterDataURI(src); safe {
				return replaceAttrSpan(tag, mStart, mEnd, `src="`+safeData+`"`)
			}
			return replaceAttrSpan(tag, mStart, mEnd, "")
		case strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://"):
			if cleanURL, valid := normalizeDecodedRemoteImageURL(src); valid {
				return replaceAttrSpan(tag, mStart, mEnd, `src="`+html.EscapeString(cleanURL)+`"`)
			}
			return replaceAttrSpan(tag, mStart, mEnd, "")
		default:
			return replaceAttrSpan(tag, mStart, mEnd, "")
		}
	})

	rewritten = sanitizeSignatureStyleAttrs(rewritten)
	return strings.TrimSpace(getSignaturePolicy().Sanitize(rewritten))
}

// SignatureHTMLToPlainText 将清洗后的签名 HTML 转换为可用于 text/plain 降级的纯文本。
func SignatureHTMLToPlainText(rawHTML string) string {
	cleaned := SanitizeSignatureHTML(rawHTML)
	if cleaned == "" {
		return ""
	}
	s := reSigBrTag.ReplaceAllString(cleaned, "\n")
	s = reSigLiOpen.ReplaceAllString(s, "• ")
	s = reSigBlockEnd.ReplaceAllString(s, "\n")
	s = reSigHrTag.ReplaceAllString(s, "\n---\n")
	s = reSigAnyTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\u00a0", " ")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	s = reSigMultiNL.ReplaceAllString(strings.Join(lines, "\n"), "\n\n")
	return strings.TrimSpace(s)
}
