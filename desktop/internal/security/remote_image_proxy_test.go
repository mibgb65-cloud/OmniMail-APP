package security

import (
	"regexp"
	"strings"
	"testing"
)

func TestRemoteImageProxyHandlesSpacesParensAndDoubleEscapedEntities(t *testing.T) {
	rawHTML := `<img src="https://cdn.example.test/assets/App Store Badge (1).png?a=1&amp;amp;b=2&amp;region=us">`
	sanitized, hasRemote := SanitizeMailHTML(rawHTML, nil)
	if !hasRemote {
		t.Fatal("含空格与圆括号的外链图片应被保留并识别")
	}
	restored := RestoreRemoteImagesProxied(sanitized, "msg-1")
	m := regexp.MustCompile(`src="([^"]+)"`).FindStringSubmatch(restored)
	if len(m) != 2 || !strings.HasPrefix(m[1], RemoteImageProxyPrefix) {
		t.Fatalf("外链图片未改写为受控代理路径: %s", restored)
	}
	mailID, targetURL, ok := ParseProxiedRemoteImagePath(m[1])
	if !ok || mailID != "msg-1" {
		t.Fatalf("代理路径解析失败: ok=%v mailID=%q", ok, mailID)
	}
	if !strings.Contains(targetURL, "App%20Store%20Badge%20%281%29.png") {
		t.Fatalf("空格与圆括号未按预期百分号编码: %q", targetURL)
	}
	if !strings.Contains(targetURL, "&amp;b=2") {
		t.Fatalf("查询参数不应被重复反转义: %q", targetURL)
	}
	if !ContainsSanitizedRemoteImage(sanitized, targetURL) {
		t.Fatalf("还原后的代理 URL 必须能通过入库 HTML 归属校验: target=%q sanitized=%q", targetURL, sanitized)
	}
}
