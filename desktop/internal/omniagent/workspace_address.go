package omniagent

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"omnimail/internal/ai"
)

func (r *Run) addressPrompt() string {
	prompt := r.Prompt
	for i, addr := range ai.AgentAddresses(r.Prompt) {
		prompt = strings.Replace(prompt, addr, fmt.Sprintf("[地址%d]", i+1), 1)
	}
	return ai.RedactOutgoingPrompt(prompt)
}

// 补充回答和通讯录地址仅在本机当前解锁周期可还原。任务检查点只保存摘要。
func (rt Runtime) addressText(r *Run, text string) string {
	initial := ai.AgentAddresses(r.Prompt)
	for _, addr := range ai.AgentAddresses(text) {
		index := slices.Index(initial, addr)
		if index < 0 {
			hash := digest(addr)
			pos := slices.Index(r.AddressHashes, hash)
			if pos < 0 {
				pos = len(r.AddressHashes)
				r.AddressHashes = append(r.AddressHashes, hash)
			}
			rt.WorkspaceReads.put(rt.Session, r.ID, addr)
			index = len(initial) + pos
		}
		text = strings.Replace(text, addr, fmt.Sprintf("[地址%d]", index+1), 1)
	}
	return ai.RedactOutgoingPrompt(text)
}

var addressToken = regexp.MustCompile(`\[地址[1-9][0-9]*\]`)

// 历史中的地址代号不能沿用本次任务的同下标地址，进入模型前统一改为不可用占位符。
func sanitizeHistoryAddresses(text string) string {
	return addressToken.ReplaceAllString(text, "[REDACTED_EMAIL]")
}

func (rt Runtime) localAddress(r *Run, value string) (string, error) {
	if !strings.Contains(value, "[地址") && !strings.Contains(value, "[REDACTED_") {
		return value, nil
	}
	addresses := ai.AgentAddresses(r.Prompt)
	for i, addr := range addresses {
		if value == fmt.Sprintf("[地址%d]", i+1) {
			return addr, nil
		}
	}
	for i, hash := range r.AddressHashes {
		if value == fmt.Sprintf("[地址%d]", len(addresses)+i+1) {
			if addr := rt.WorkspaceReads.load(rt.Session, r.ID, hash); addr != "" {
				return addr, nil
			}
			break
		}
	}
	return "", errArguments
}

// 保留模型原有的代号用于协议续接和节选核验。实际检索条件仅在本机展开。
func (rt Runtime) localQuery(r *Run, query string) (string, error) {
	for _, key := range addressToken.FindAllString(query, -1) {
		addr, err := rt.localAddress(r, key)
		if err != nil {
			return "", err
		}
		query = strings.Replace(query, key, addr, 1)
	}
	if strings.Contains(query, "[地址") || strings.Contains(query, "[REDACTED_EMAIL]") {
		return "", errArguments
	}
	return query, nil
}
