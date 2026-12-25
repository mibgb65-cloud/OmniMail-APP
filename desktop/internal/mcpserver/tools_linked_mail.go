package mcpserver

import (
	"bytes"
	"encoding/json"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/musemail"
	"omnimail/internal/workbuddymail"
)

type linkedMailInput struct {
	Resource  string `json:"resource"`
	AccountID string `json:"accountId"`
	AliasID   string `json:"aliasId"`
	MessageID string `json:"messageId"`
	ThreadID  string `json:"threadId"`
	Direction string `json:"direction"`
	Query     string `json:"query"`
	Cursor    string `json:"cursor"`
	PageSize  int    `json:"pageSize"`
	materialInput
}

func (m *Manager) SetLinkedMailboxes(muse *musemail.Manager, workBuddy *workbuddymail.Manager) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.museMail, m.workBuddyMail = muse, workBuddy
}

func (m *Manager) toolReadLinkedMailbox(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var input linkedMailInput
	if json.Unmarshal(raw, &input) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "接入邮箱读取参数无效")
	}
	for _, field := range []struct {
		value string
		limit int
	}{{input.Resource, 64}, {input.AccountID, 128}, {input.AliasID, 256}, {input.MessageID, 512}, {input.ThreadID, 512}, {input.Direction, 16}, {input.Query, 1024}, {input.Cursor, 512}, {input.AttachmentID, 256}} {
		if !validInputText(field.value, field.limit) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "接入邮箱读取参数无效")
		}
	}
	m.mu.Lock()
	muse, workBuddy := m.museMail, m.workBuddyMail
	m.mu.Unlock()
	session := *gctx.Session
	session.Ctx = gctx.context()
	var data any
	var err error
	if strings.HasPrefix(input.Resource, "muse_") {
		if muse == nil {
			return toolOutcome{}, apperr.New(apperr.CodeNotFound, "Muse 连接尚未就绪")
		}
		switch input.Resource {
		case "muse_status":
			data = muse.GetStatus(&session)
		case "muse_threads":
			data, err = muse.AgentListThreads(gctx.context(), &session, input.Cursor)
		case "muse_thread":
			data, err = muse.AgentGetThread(gctx.context(), &session, input.ThreadID)
		default:
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "未知的 Muse 读取资源")
		}
	} else {
		if workBuddy == nil {
			return toolOutcome{}, apperr.New(apperr.CodeNotFound, "WorkBuddy 连接尚未就绪")
		}
		switch input.Resource {
		case "workbuddy_accounts":
			data, err = workBuddy.GetStatusAndAliases(&session, input.AccountID)
		case "workbuddy_messages":
			if input.PageSize == 0 {
				input.PageSize = 50
			}
			if input.PageSize < 1 || input.PageSize > 100 {
				return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "单页数量应为 1 至 100")
			}
			if input.Direction == "" {
				input.Direction = "inbox"
			}
			if input.Direction != "inbox" && input.Direction != "sent" {
				return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "邮件方向应为 inbox 或 sent")
			}
			if input.Query == "" {
				data, err = workBuddy.ListMessages(&session, input.AccountID, input.AliasID, input.Direction, input.Cursor, input.PageSize)
			} else {
				data, err = workBuddy.SearchMessages(&session, input.AccountID, input.AliasID, input.Direction, input.Query, input.Cursor, input.PageSize)
			}
		case "workbuddy_message":
			data, err = workBuddy.GetMessageDetail(&session, input.AccountID, input.AliasID, input.MessageID)
		case "workbuddy_attachment":
			parsed, parseErr := parseMaterialInput(raw)
			if parseErr != nil {
				return toolOutcome{}, parseErr
			}
			attachment, downloadErr := workBuddy.DownloadAttachment(&session, input.AccountID, input.AliasID, input.MessageID, input.AttachmentID)
			if downloadErr != nil {
				return toolOutcome{}, downloadErr
			}
			data, err = readMaterial(gctx, attachment.Filename, attachment.ContentType, bytes.NewReader(attachment.Data), int64(len(attachment.Data)), parsed)
		default:
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "未知的接入邮箱读取资源")
		}
	}
	return toolOutcome{Data: data, Summary: "读取接入邮箱业务资料 · " + input.Resource}, err
}
