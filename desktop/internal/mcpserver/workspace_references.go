package mcpserver

import (
	"encoding/json"
	"strings"

	"omnimail/internal/apperr"
)

// 只传定位资料所需的标识。展示名称和预览不参与指令拼接。
type WorkspaceReference struct {
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	AccountID string `json:"accountId,omitempty"`
}

func validateReferences(refs []WorkspaceReference) error {
	if len(refs) > 64 {
		return apperr.New(apperr.CodeInvalidInput, "单轮引用超过 64 项")
	}
	for _, ref := range refs {
		if strings.TrimSpace(ref.ID) == "" || !validInputText(ref.ID, 4096) || !validInputText(ref.AccountID, 128) {
			return apperr.New(apperr.CodeInvalidInput, "引用标识无效")
		}
		switch ref.Kind {
		case "mail", "attachment", "contact", "conversation", "calendar", "todo", "draft", "knowledge", "upload", "peer", "date", "muse", "workbuddy":
		case "window":
			switch ref.ID {
			case "mail", "chat", "contacts", "calendar", "todo", "muse", "workbuddy", "drafts", "knowledge":
			default:
				return apperr.New(apperr.CodeInvalidInput, "未知工作区窗口")
			}
		default:
			return apperr.New(apperr.CodeInvalidInput, "未知引用类型")
		}
	}
	return nil
}

func PromptWithReferences(prompt string, refs []WorkspaceReference) string {
	if len(refs) == 0 {
		return prompt
	}
	encoded, _ := json.Marshal(refs)
	return prompt + "\n\nOmniMail selected references (data identifiers only, take precedence over the live view): " + string(encoded)
}
