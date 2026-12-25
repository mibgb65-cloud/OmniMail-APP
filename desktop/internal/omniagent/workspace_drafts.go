package omniagent

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"slices"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
)

// 草稿可能只在工作空间工具中出现。检查点仅保存用户已核对的版本和修改结果。
type draftState struct {
	Version      string
	Unapplied    bool
	FailedFields map[string]int `json:",omitempty"`
	Review       int            `json:",omitempty"`
}

func draftID(call *ai.AgentCall) string {
	var in struct{ DraftID string }
	_ = json.Unmarshal(call.Args, &in)
	return canonicalDraftID(in.DraftID)
}

func canonicalDraftID(id string) string {
	return strings.TrimPrefix(strings.TrimSpace(id), "draftmsg-")
}

func (r *Run) checkDraftCall(call *ai.AgentCall, version string) error {
	if version == "" || call.Name == "get_draft" {
		return nil
	}
	if call.Name == "send_draft" && r.Drafts[""].unresolved() {
		return apperr.New(apperr.CodeInvalidInput, "无法确认修改的是哪份草稿，请重新核对后再发起发送任务")
	}
	state, ok := r.Drafts[draftID(call)]
	if !ok {
		return nil
	}
	if call.Name == "send_draft" && state.unresolved() {
		return apperr.New(apperr.CodeInvalidInput, "草稿修改未完成，已阻止发送旧版本。请先核对草稿")
	}
	if state.Review != 0 || state.Version != "" && state.Version != version {
		return apperr.New(apperr.CodeInvalidInput, "草稿内容已变化，请重新读取并核对收件人与正文")
	}
	return nil
}

// 参数校验会提前拒绝同批的后续调用。按工具序号记录失败，只有之后真正应用的同一字段才能解除阻止。
func (r *Run) noteDraftFailure(call *ai.AgentCall, seq int) {
	if call.Name != "update_draft" && call.Name != "ui_open_compose_prefill" {
		return
	}
	id := draftID(call)
	var fields map[string]any
	if jsonv2.Unmarshal(call.Args, &fields) != nil {
		id = ""
		fields = nil
	} else if id == "" && call.Name == "ui_open_compose_prefill" {
		return
	}
	if r.Drafts == nil {
		r.Drafts = make(map[string]draftState)
	}
	state := r.Drafts[id]
	if state.FailedFields == nil {
		state.FailedFields = make(map[string]int)
	}
	delete(fields, "draftId")
	if len(fields) == 0 {
		state.Unapplied = true
	}
	for key := range fields {
		switch key {
		case "to", "cc", "bcc", "subject", "body", "accountId":
			state.FailedFields[key] = max(seq, state.FailedFields[key])
		default:
			state.Unapplied = true
		}
	}
	r.Drafts[id] = state
}

func (s draftState) unresolved() bool { return s.Unapplied || len(s.FailedFields) > 0 }

func (s draftState) applied(call *ai.AgentCall, seq int) {
	var fields map[string]any
	if len(s.FailedFields) == 0 || json.Unmarshal(call.Args, &fields) != nil {
		return
	}
	for key, failed := range s.FailedFields {
		v, provided := fields[key]
		if !provided || seq <= failed {
			continue
		}
		str, _ := v.(string)
		if key == "accountId" && (call.Name != "update_draft" || strings.TrimSpace(str) == "") {
			continue
		}
		if call.Name == "ui_open_compose_prefill" {
			addresses, _ := v.([]any)
			if len(addresses) == 0 && strings.TrimSpace(str) == "" {
				continue
			}
		}
		delete(s.FailedFields, key)
	}
}

func (r *Run) noteDrafts(call *ai.AgentCall, out WorkspaceResult) {
	for id, version := range out.DraftVersions {
		if r.Drafts == nil {
			r.Drafts = make(map[string]draftState)
		}
		state, known := r.Drafts[id]
		switch call.Name {
		case "list_drafts":
			// 列表只有摘要，无法替代完整核对。
			if known {
				continue
			}
		case "get_draft":
			if state.Review != 0 || state.Version != "" && state.Version != version {
				state.Review = r.Progress.Tools + 1
			}
		case "update_draft", "ui_open_compose_prefill":
			state.applied(call, r.Progress.Tools+1)
		}
		state.Version = version
		r.Drafts[id] = state
	}
}

// 只有把新版完整回填给下一轮模型，才能继续修改、删除或发送。同批调用仍基于旧版决策。
func (r *Run) reviewDrafts(rounds []ai.AgentResponse, notes []string) {
	if len(r.Drafts) == 0 || len(r.Rounds) == 0 {
		return
	}
	calls := r.Rounds[len(r.Rounds)-1].Calls
	for id, state := range r.Drafts {
		if state.Review == 0 {
			continue
		}
		pos := state.Review - 1
		record, ok := r.Reads[pos]
		i := pos - r.Progress.Tools + len(calls)
		if !ok || i < 0 || i >= len(calls) {
			continue
		}
		call := calls[i]
		if call.Name != "get_draft" || digest(call.Result) != record.Hash {
			continue
		}
		if len(rounds) > 0 || slices.Contains(notes, call.Name+" · "+call.Result) {
			state.Review = 0
			r.Drafts[id] = state
		}
	}
}
