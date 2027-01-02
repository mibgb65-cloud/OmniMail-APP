package omniagent

import (
	"encoding/json"
	"slices"

	"omnimail/internal/ai"
	"omnimail/internal/automation"
)

// 按序列化体积分配上下文。保留最近几轮完整的原生请求和回填，
// 仅在出站时节选较早的结果，检查点和操作记录仍可按原编号复核。
func toolContext(rounds []ai.AgentResponse, fresh bool) ([]ai.AgentResponse, []string) {
	remaining := 160 << 10
	first := len(rounds)
	for first > 0 && !fresh {
		round := rounds[first-1]
		// 协议续接字段不参与检查点序列化，出站时仍占用上下文。
		if round.ReasoningContent != nil {
			raw, _ := json.Marshal(*round.ReasoningContent)
			remaining -= len(raw)
		}
		data, err := json.Marshal(round)
		if err != nil || len(data) > remaining {
			break
		}
		remaining -= len(data)
		first--
	}
	if first == 0 {
		return rounds, nil
	}
	// 丢失原生签名或单批结果过大时，从已核验的工具结果继续。
	recent, earlier, answers := 48<<10, 24<<10, 16<<10
	var notes []string
	clipped := false
	for i := first - 1; i >= 0; i-- {
		calls := rounds[i].Calls
		for j := len(calls) - 1; j >= 0; j-- {
			call := calls[j]
			label := call.Name
			// 暂停恢复后模型可能丢失原生调用参数。区分已读的任务详情、列表和运行记录。
			if call.Name == "read_automations" {
				var q automation.Inquiry
				if json.Unmarshal(call.Args, &q) == nil && q.Validate() == nil {
					label += "(section=" + q.Section + ")"
				}
			}
			value := label + " · " + call.Result
			budget := &recent
			if call.Name == "request_input" {
				budget = &answers
			} else if recent < len(value) {
				budget = &earlier
				value = clip(value, 180)
				clipped = true
			}
			if len(value) > *budget {
				clipped = true
				continue
			}
			*budget -= len(value)
			notes = append(notes, value)
		}
	}
	if clipped {
		notes = append(notes, "早期工具结果已节选。需要具体细节时请按资料编号重新核对。")
	}
	slices.Reverse(notes)
	return rounds[first:], notes
}
