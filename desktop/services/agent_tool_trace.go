package services

import "omnimail/internal/agentharness"

// 新事件按调用编号配对。旧引擎没有编号时，才按工具名匹配尚在执行的旧记录。
func mergeToolTrace(buf []agentharness.ToolTraceItem, item agentharness.ToolTraceItem) []agentharness.ToolTraceItem {
	for i, current := range buf {
		if item.CallID != current.CallID {
			continue
		}
		if item.CallID == "" && (item.Status == "running" || current.ToolName != item.ToolName || current.Status != "running") {
			continue
		}
		if current.Status == "running" || item.Status != "running" {
			buf[i] = item
		}
		return buf
	}
	return append(buf, item)
}
