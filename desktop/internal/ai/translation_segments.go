package ai

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

const (
	maxTranslationSegments   = 800
	maxTranslationTotalRunes = 100000
	safeFreeSegmentRunes     = 700
	safeAISegmentRunes       = 1500
	minSplitFallbackRunes    = 200
)

var hiddenMailText = regexp.MustCompile(`(?i)(?:^|;)\s*(?:display\s*:\s*none|visibility\s*:\s*hidden)\b`)

func safeSegmentRunes(provider string) int {
	if provider == config.TranslationProviderFree {
		return safeFreeSegmentRunes
	}
	return safeAISegmentRunes
}

func mailTranslationSegments(markup, text string) ([]string, error) {
	if len(markup) > 2*1024*1024 || len(text) > 2*1024*1024 {
		return nil, translationSizeError()
	}
	seen := make(map[string]bool)
	var segments []string
	add := func(raw string) {
		value := strings.TrimSpace(raw)
		if !seen[value] && canTranslateText(value) {
			seen[value] = true
			segments = append(segments, value)
		}
	}
	if markup == "" {
		for _, para := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			add(para)
		}
		return segments, nil
	}
	nodes, err := html.ParseFragment(strings.NewReader(markup), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil, apperr.New(apperr.CodeInvalidInput, "无法读取邮件正文排版")
	}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			add(node.Data)
			return
		}
		switch node.Data {
		case "script", "style", "pre", "code", "textarea", "template", "svg", "math", "title", "noscript":
			return
		}
		for _, attr := range node.Attr {
			if attr.Key == "hidden" || (attr.Key == "style" && hiddenMailText.MatchString(attr.Val)) {
				return
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	for _, node := range nodes {
		walk(node)
	}
	return segments, nil
}

func translationSizeError() error {
	return apperr.New(apperr.CodeInvalidInput, "邮件正文超过单次翻译上限，原文保留不变")
}

func batchTranslationSegments(segments []string) ([][]string, error) {
	return batchTranslationSegmentsForProvider(segments, config.TranslationProviderAI)
}

func batchTranslationSegmentsForProvider(segments []string, provider string) ([][]string, error) {
	if len(segments) > maxTranslationSegments {
		return nil, translationSizeError()
	}
	maxSegments, preferredSize := 10, 2400
	if provider == config.TranslationProviderFree {
		maxSegments, preferredSize = 6, 1100
	}
	singleLimit := safeSegmentRunes(provider)
	var batches [][]string
	var batch []string
	total, size := 0, 0
	for _, segment := range segments {
		length := utf8.RuneCountInString(segment)
		total += length
		if total > maxTranslationTotalRunes {
			return nil, translationSizeError()
		}
		if length > singleLimit {
			if len(batch) > 0 {
				batches = append(batches, batch)
				batch, size = nil, 0
			}
			batches = append(batches, []string{segment})
			continue
		}
		if len(batch) > 0 && (len(batch) >= maxSegments || size+length > preferredSize) {
			batches = append(batches, batch)
			batch, size = nil, 0
		}
		batch, size = append(batch, segment), size+length
	}
	if len(batch) > 0 {
		batches = append(batches, batch)
	}
	return batches, nil
}

func resolveWorkerCount(override int, provider string, batchCount int) int {
	if override > 0 {
		return override
	}
	if batchCount < 4 {
		return 1
	}
	if provider == config.TranslationProviderFree {
		return 2
	}
	return 3
}

func buildOutboundBatches(in translationInput, batches [][]string) [][]string {
	if !in.redact {
		return batches
	}
	safe := make(map[string]string, len(in.all))
	for i, s := range redactOTPInSegments(in.all) {
		safe[in.all[i]] = RedactOutgoingPrompt(s)
	}
	out := make([][]string, len(batches))
	for i, batch := range batches {
		mapped := make([]string, len(batch))
		for j, s := range batch {
			mapped[j] = safe[s]
		}
		out[i] = mapped
	}
	return out
}
