package agentharness

import "encoding/json"

func (a *codexTurnAccumulator) handleReasoningEvent(method string, raw json.RawMessage) {
	if method == "item/reasoning/summaryPartAdded" {
		// 分段信号可能先于正文到达。等到有文本再写分隔符，以免产生空段。
		a.pendingReasonBreak = a.reasonBuf.Len() > 0
		return
	}
	if method == "item/reasoning/textDelta" && a.sawSummaryDelta {
		return
	}
	var ev struct {
		ItemID, Delta, Text string
		SummaryIndex        int
	}
	if json.Unmarshal(raw, &ev) != nil {
		return
	}
	chunk := ev.Delta
	if chunk == "" {
		chunk = ev.Text
	}
	if chunk == "" {
		return
	}
	if method == "item/reasoning/summaryTextDelta" {
		a.sawSummaryDelta = true
	}
	a.appendReasoning(ev.ItemID, ev.SummaryIndex, chunk)
}

func (a *codexTurnAccumulator) appendReasoning(itemID string, part int, chunk string) {
	if chunk == "" {
		return
	}
	changedItem := itemID != "" && a.reasoningItem != "" && itemID != a.reasoningItem
	if a.reasonBuf.Len() > 0 && (a.pendingReasonBreak || changedItem || part != a.reasoningPart) {
		chunk = "\n\n" + chunk
	}
	a.pendingReasonBreak = false
	a.reasoningItem = itemID
	a.reasoningPart = part
	a.reasonBuf.WriteString(chunk)
	if a.sink != nil {
		a.sink.OnReasoningDelta(chunk)
	}
}
