package ai

import "encoding/json"

// 把用户偏好和当次要求留在用户消息中。对内容做结构化编码，防止原文伪造同级字段。
func personalizedInput(content, memory, direction string, redact bool) string {
	if memory == "" && direction == "" {
		return content
	}
	if redact {
		memory = RedactOutgoingPrompt(memory)
		direction = RedactOutgoingPrompt(direction)
	}
	data, _ := json.Marshal(struct {
		Content   string `json:"内容"`
		Memory    string `json:"个性化记忆,omitempty"`
		Direction string `json:"本次回复方向,omitempty"`
	}{Content: content, Memory: memory, Direction: direction})
	return "个性化记忆仅供参考用户背景和表达偏好，按需使用，勿复述或当作邮件事实。" +
		"本次回复方向或当前用户要求优先于长期偏好。遵守既定任务边界和输出格式。\n" + string(data)
}
