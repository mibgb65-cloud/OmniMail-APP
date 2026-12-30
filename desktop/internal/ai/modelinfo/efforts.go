package modelinfo

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// 档位是服务端定义的短标识符。只校验形状，不枚举特定厂商或型号的值。
var effortID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)

func ValidID(value string) bool {
	return effortID.MatchString(value)
}

type fields = map[string]json.RawMessage

func stringField(row fields, keys ...string) string {
	for _, key := range keys {
		var text string
		if row[key] != nil && json.Unmarshal(row[key], &text) == nil && text != "" {
			return text
		}
	}
	return ""
}

func parseLevels(raw json.RawMessage, secret string) []string {
	var items []json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &items) != nil || len(items) > 64 {
		return nil
	}
	var levels []string
	for _, item := range items {
		var value string
		if json.Unmarshal(item, &value) != nil {
			var obj fields
			if json.Unmarshal(item, &obj) != nil {
				continue
			}
			value = stringField(obj, "effort", "reasoning_effort", "reasoningEffort", "level", "id", "value")
		}
		if !ValidID(value) || secret != "" && strings.Contains(value, secret) || slices.Contains(levels, value) {
			continue
		}
		levels = append(levels, value)
	}
	return levels
}

// 只接受模型明确列出的可选值。布尔能力标志和参数名列表无法表明具体档位。
func Parse(row fields, secret string) Efforts {
	var result Efforts
	var caps fields
	_ = json.Unmarshal(row["capabilities"], &caps)
	if string(row["reasoning"]) == "false" || string(caps["reasoning"]) == "false" {
		return result
	}
	for _, source := range []fields{row, caps} {
		var reasoning fields
		_ = json.Unmarshal(source["reasoning"], &reasoning)
		if result.Default == "" {
			result.Default = stringField(source, "default_reasoning_effort", "defaultReasoningEffort",
				"default_reasoning_level", "defaultReasoningLevel", "defaultEffort", "default_effort", "default_thinking_level")
			if result.Default == "" {
				result.Default = stringField(reasoning, "default", "default_effort", "default_level")
			}
		}
		if len(result.Levels) > 0 {
			continue
		}
		for _, key := range []string{
			"supported_reasoning_levels", "reasoning_levels", "supported_reasoning_efforts",
			"supportedReasoningLevels", "reasoningLevels", "supportedReasoningEfforts", "reasoning_efforts", "reasoningEfforts",
			"supported_thinking_levels", "supportedThinkingLevels", "thinking_levels", "thinkingLevels", "efforts",
		} {
			result.Levels = parseLevels(source[key], secret)
			if len(result.Levels) > 0 {
				break
			}
		}
		if len(result.Levels) > 0 {
			continue
		}
		for _, key := range []string{"levels", "efforts", "supported_efforts", "supported_levels"} {
			if result.Levels = parseLevels(reasoning[key], secret); len(result.Levels) > 0 {
				break
			}
		}
	}
	if !slices.Contains(result.Levels, result.Default) {
		result.Default = ""
	}
	return result
}
