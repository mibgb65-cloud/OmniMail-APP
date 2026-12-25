package ai

import (
	"encoding/json"
	"strconv"
	"strings"
)

const (
	maxBatchJSONBytes     = 512 * 1024
	maxSingleSegmentBytes = 160000
	maxPlainReplyBytes    = 200000
)

func readIndexedTranslations(raw string, count int) ([]string, error) {
	invalid := markSplittable(translationServiceFailure("翻译服务返回的片段不完整，原文未更改"))
	if count <= 0 || len(raw) > maxBatchJSONBytes {
		return nil, invalid
	}
	start, end := strings.IndexByte(raw, '{'), strings.LastIndexByte(raw, '}')
	if start < 0 || end < start {
		return nil, invalid
	}
	var decoded map[string]any
	dec := json.NewDecoder(strings.NewReader(raw[start : end+1]))
	dec.UseNumber()
	if dec.Decode(&decoded) != nil {
		return nil, invalid
	}
	result := make([]string, count)
	filled := make([]bool, count)
	for k, v := range decoded {
		trimmedKey := strings.TrimSpace(k)
		idx, err := strconv.Atoi(trimmedKey)
		if err != nil {
			continue
		}
		if idx < 0 || idx >= count || filled[idx] {
			return nil, invalid
		}
		var strVal string
		switch tv := v.(type) {
		case string:
			strVal = tv
		case json.Number:
			strVal = tv.String()
		default:
			return nil, invalid
		}
		text := strings.TrimSpace(strVal)
		if text == "" || len(text) > maxSingleSegmentBytes {
			return nil, invalid
		}
		result[idx] = text
		filled[idx] = true
	}
	for _, ok := range filled {
		if !ok {
			return nil, invalid
		}
	}
	return result, nil
}

func parseTranslationBatch(raw string, count int) (string, []string, error) {
	var result struct {
		Source   string   `json:"source"`
		Segments []string `json:"segments"`
	}
	invalid := markSplittable(translationServiceFailure("翻译服务返回的片段不完整，原文未更改"))
	start, end := strings.IndexByte(raw, '{'), strings.LastIndexByte(raw, '}')
	if count <= 0 || start < 0 || end < start || end-start > maxBatchJSONBytes ||
		json.Unmarshal([]byte(raw[start:end+1]), &result) != nil || len(result.Segments) != count {
		return "", nil, invalid
	}
	for i, text := range result.Segments {
		result.Segments[i] = strings.TrimSpace(text)
		if result.Segments[i] == "" || len(result.Segments[i]) > maxSingleSegmentBytes {
			return "", nil, invalid
		}
	}
	return result.Source, result.Segments, nil
}

func readPlainTranslation(raw string) (string, error) {
	invalid := markSplittable(translationServiceFailure("翻译服务未返回有效译文，原文未更改"))
	text := strings.TrimSpace(raw)
	if strings.HasPrefix(text, "```") && strings.HasSuffix(text, "```") {
		inner := strings.TrimSuffix(strings.TrimPrefix(text, "```"), "```")
		if nl := strings.IndexByte(inner, '\n'); nl >= 0 && nl < 20 && !strings.ContainsAny(inner[:nl], " \t{") {
			inner = inner[nl+1:]
		}
		text = strings.TrimSpace(inner)
	}
	if text == "" || len(text) > maxPlainReplyBytes {
		return "", invalid
	}
	return text, nil
}
