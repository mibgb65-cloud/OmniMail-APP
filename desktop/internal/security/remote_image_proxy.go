package security

import (
	"encoding/base64"
	"errors"
	"html"
	"net"
	"net/url"
	"path"
	"strings"
)

const RemoteImageProxyPrefix = "/omnimail-remote-image/"

func BuildProxiedRemoteImageURL(mailID, rawURL string) string {
	cleanURL, ok := sanitizeRemoteImageURL(rawURL)
	if !ok || strings.TrimSpace(mailID) == "" {
		return ""
	}
	return buildProxiedRemoteImageURLFromClean(mailID, cleanURL)
}

func buildProxiedRemoteImageURLFromClean(mailID, cleanURL string) string {
	if cleanURL == "" || strings.TrimSpace(mailID) == "" {
		return ""
	}
	enc := base64.RawURLEncoding.EncodeToString([]byte(cleanURL))
	return RemoteImageProxyPrefix + url.PathEscape(strings.TrimSpace(mailID)) + "/" + enc + "/" + safeRemoteImageFilename(cleanURL)
}

func ParseProxiedRemoteImagePath(rawPath string) (string, string, bool) {
	if !strings.HasPrefix(rawPath, RemoteImageProxyPrefix) {
		return "", "", false
	}
	rest := strings.TrimPrefix(rawPath, RemoteImageProxyPrefix)
	parts := strings.Split(rest, "/")
	if len(parts) < 2 || len(parts) > 3 {
		return "", "", false
	}
	mailID, err := url.PathUnescape(strings.TrimSpace(parts[0]))
	if err != nil || mailID == "" || len(mailID) > 512 || strings.ContainsAny(mailID, "/\\\x00") {
		return "", "", false
	}
	if len(parts[1]) == 0 || len(parts[1]) > 8192 {
		return "", "", false
	}
	decoded, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", "", false
	}
	cleanURL, ok := normalizeDecodedRemoteImageURL(string(decoded))
	if !ok {
		return "", "", false
	}
	return mailID, cleanURL, true
}

func safeRemoteImageFilename(cleanURL string) string {
	u, err := url.Parse(cleanURL)
	if err != nil {
		return "image"
	}
	base := path.Base(strings.TrimSpace(u.Path))
	if base == "" || base == "." || base == "/" {
		return "image"
	}
	var b strings.Builder
	for _, r := range base {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
			if b.Len() >= 64 {
				break
			}
		}
	}
	out := strings.Trim(b.String(), ".")
	if out == "" {
		return "image"
	}
	return out
}

// RestoreRemoteImagesProxied 将邮件正文与样式中的外链图片改写为受控本地转发路径，使 WebView 请求走所属账户代理。
func RestoreRemoteImagesProxied(sanitizedHTML, mailID string) string {
	if strings.TrimSpace(mailID) == "" {
		return RestoreRemoteImages(sanitizedHTML)
	}
	out := sanitizedHTML
	if strings.Contains(out, "data-omnimail-src=") {
		out = reDataOmniSrc.ReplaceAllStringFunc(out, func(attr string) string {
			m := reDataOmniSrc.FindStringSubmatch(attr)
			if len(m) < 2 {
				return ""
			}
			cleanURL, ok := sanitizeRemoteImageURL(m[1])
			if !ok {
				return ""
			}
			proxied := buildProxiedRemoteImageURLFromClean(mailID, cleanURL)
			if proxied == "" {
				return ""
			}
			return `src="` + proxied + `" data-omnimail-remote-src="` + html.EscapeString(cleanURL) + `"`
		})
	}
	return restoreStashedBackgroundsWithMapper(out, func(cleanURL string) string {
		return buildProxiedRemoteImageURLFromClean(mailID, cleanURL)
	})
}

func ContainsSanitizedRemoteImage(sanitizedHTML, targetURL string) bool {
	cleanTarget, ok := normalizeDecodedRemoteImageURL(targetURL)
	if !ok || sanitizedHTML == "" {
		return false
	}
	for _, m := range reDataOmniSrc.FindAllStringSubmatch(sanitizedHTML, -1) {
		if len(m) >= 2 {
			if c, valid := sanitizeRemoteImageURL(m[1]); valid && c == cleanTarget {
				return true
			}
		}
	}
	if strings.Contains(sanitizedHTML, encodeStashedCSSURL(cleanTarget)) {
		return true
	}
	for _, m := range reDataOmniBgAttr.FindAllStringSubmatch(sanitizedHTML, -1) {
		if len(m) >= 3 {
			for _, part := range strings.Split(html.UnescapeString(firstNonEmpty(m[1], m[2])), "\n") {
				if c, valid := normalizeDecodedRemoteImageURL(part); valid && c == cleanTarget {
					return true
				}
			}
		}
	}
	return false
}

func ValidateRemoteImageTarget(u *url.URL) error {
	if u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return errors.New("外链图片地址无效")
	}
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(u.Hostname()), "."))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return errors.New("禁止访问本机或内网图片地址")
	}
	if ip := net.ParseIP(host); ip != nil {
		return CheckPublicRemoteImageIP(ip)
	}
	return nil
}

func CheckPublicRemoteImageIP(ip net.IP) error {
	if ip == nil {
		return errors.New("无效的目标 IP")
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if !ip.IsGlobalUnicast() || ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return errors.New("禁止访问本机或内网 IP")
	}
	return nil
}
