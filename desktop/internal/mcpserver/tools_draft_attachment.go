package mcpserver

import (
	"encoding/json"
	"os"

	"omnimail/internal/apperr"
	"omnimail/internal/outbox"
)

func (m *Manager) toolReadDraftAttachment(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	input, err := parseMaterialInput(raw)
	if err != nil {
		return toolOutcome{}, err
	}
	var draftID struct {
		DraftID string `json:"draftId"`
	}
	if json.Unmarshal(raw, &draftID) != nil || draftID.DraftID == "" || !validInputText(draftID.DraftID, 128) || input.AttachmentID == "" || !validInputText(input.AttachmentID, 128) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "草稿或附件 ID 无效")
	}
	draft, err := outbox.GetDraft(gctx.Session.DB, draftID.DraftID)
	if err != nil {
		return toolOutcome{}, err
	}
	_, allowed, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowed[draft.AccountID]; !ok {
		return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "草稿所属邮箱未授权")
	}
	for _, attachment := range draft.Attachments {
		if attachment.ID != input.AttachmentID {
			continue
		}
		source, err := os.Open(attachment.FilePath)
		if err != nil {
			return toolOutcome{}, err
		}
		defer source.Close()
		result, err := readMaterialFile(gctx, attachment.Name, attachment.MimeType, source, input)
		if err != nil {
			return toolOutcome{}, err
		}
		result.Data["draftId"], result.Data["attachmentId"] = draft.ID, attachment.ID
		return toolOutcome{Data: result, Summary: "读取草稿附件内容"}, nil
	}
	return toolOutcome{}, apperr.New(apperr.CodeNotFound, "找不到此草稿中的附件")
}
