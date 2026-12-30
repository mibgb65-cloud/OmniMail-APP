package services

import (
	"encoding/json"

	"omnimail/internal/omniagent"
)

// 对话提交时冻结视图，恢复或队列出队时继续使用原选中项。
func bindOmniWorkspace(in *omniagent.Request, req SendAgentTurnRequest, profile string) error {
	in.ApprovalMode = req.ApprovalMode
	w := req.WorkspaceContext
	if w == nil {
		if req.PinWorkspace || req.ApprovalMode == "auto" {
			return omniagent.ErrScope
		}
		return nil
	}
	if err := w.Validate(); err != nil {
		return err
	}
	if w.ProfileID != profile || w.Automated {
		return omniagent.ErrScope
	}
	for _, ref := range w.References {
		kind := ref.Kind
		switch kind {
		case "todo":
			kind = "calendar"
		case "conversation", "peer", "window", "date", "workbuddy", "muse":
			// 仅是定位标识，业务工具按当前权限重新读取。
			continue
		}
		in.Sources = append(in.Sources, omniagent.Source{Kind: kind, ID: ref.ID, Account: ref.AccountID})
	}
	if len(w.References) == 0 && w.SelectedMailID != "" {
		in.AutoSelected = true
		in.Sources = append(in.Sources, omniagent.Source{Kind: "mail", ID: w.SelectedMailID})
	}
	var err error
	in.WorkspaceSnapshot, err = json.Marshal(w)
	return err
}
