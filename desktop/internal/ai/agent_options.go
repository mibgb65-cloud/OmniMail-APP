package ai

import (
	"encoding/json"
	"regexp"
)

type agentOptionError struct {
	Message string
	Param   string
	Code    string
}

var (
	effortOption   = regexp.MustCompile(`(?i)\b(reasoning_effort|output_config(\.effort)?|thinking_?level|thinking_?config|effort)\b`)
	streamRejected = optionRejection(`(?:\bstream(?:ing|generatecontent)?\b|流式(?:请求|输出|回复)?)`)
	toolsRejected  = optionRejection(`(?:\btools?(?: calling| use)?\b|\bfunction calling\b|工具(?:调用)?)`)
	streamOnly     = regexp.MustCompile(`(?i)\b(?:in|with|while) streaming\b|流式模式|流式输出时`)
	rejectedParam  = regexp.MustCompile(`(?i)\b(?:unsupported|unknown parameter|not supported|does not support)\b|不支持`)
)

func optionRejection(option string) *regexp.Regexp {
	before := `(?:unsupported|unknown parameter|does not support|not supported|不支持)(?: the)?(?: parameter| field| argument)?[\s:'"：]*`
	after := `['"\s:]*(?:parameter |mode )?(?:is |are )?(?:not supported|unsupported|不支持)`
	// 跳过 tools[0] 和 tools.0 等嵌套字段。
	end := `(?:$|[^.\[]|\.(?:$|\s))`
	return regexp.MustCompile(`(?i)` + before + option + end + "|" + option + after)
}

// 只在服务明确拒绝当前能力时重发。优先使用出错字段，避免误判
// upstream、stream_options 或某个工具的参数校验错误。
func rejectedAgentOption(data []byte, input AgentRequest) error {
	var response struct {
		agentOptionError
		Error agentOptionError
	}
	message := string(data)
	var param, code string
	if json.Unmarshal(data, &response) == nil {
		detail := response.agentOptionError
		if response.Error != (agentOptionError{}) {
			detail = response.Error
		}
		message = detail.Message
		param, code = detail.Param, detail.Code
	}
	if input.Effort != "" && effortOption.MatchString(param+" "+message) {
		return &ProviderError{RunStatus: "invalid-request", Message: "模型未接受所选思考强度，请切换为“默认”后重试。"}
	}
	if param != "" && code != "unsupported_parameter" && code != "unknown_parameter" && !rejectedParam.MatchString(message) {
		return nil
	}
	tools := len(input.Tools) > 0 && (param == "tools" || param == "" && toolsRejected.MatchString(message))
	stream := param == "stream" || param == "" && streamRejected.MatchString(message)
	// 仅流式模式无法调用工具时，先保留工具，用普通请求继续本轮。
	if input.OnText != nil && (stream || tools && streamOnly.MatchString(message)) {
		return ErrUnsupportedStream
	}
	if tools {
		return ErrUnsupportedTools
	}
	return nil
}
