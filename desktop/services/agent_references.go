package services

import (
	"context"
	"database/sql"
	"strings"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
)

type AgentReferenceOption struct {
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	AccountID string `json:"accountId,omitempty"`
	Label     string `json:"label"`
	Detail    string `json:"detail,omitempty"`
}

// 仅检索选项，正文与附件在发起任务后由当前工作空间的工具按需读取。
func (s *AgentService) SearchReferences(ctx context.Context, profileID, query string) ([]AgentReferenceOption, error) {
	session, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	if profileID != session.Meta.ID {
		return nil, apperr.New(apperr.CodeMcpProfileInactive, "工作空间已切换")
	}
	if !utf8.ValidString(query) || utf8.RuneCountInString(query) > 128 {
		return nil, apperr.New(apperr.CodeInvalidInput, "引用关键词过长")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(session.Ctx, cancel)
	defer stop()
	results, err := searchReferences(ctx, session.DB, strings.TrimSpace(query))
	if err != nil {
		return nil, err
	}
	dir := config.LoadProfileSettings(session.ProfileDir).AgentKnowledgeDir
	if dir != "" {
		results = append(results, knowledgeReferences(ctx, dir, strings.TrimSpace(query))...)
	}
	return results, ctx.Err()
}

func searchReferences(ctx context.Context, db *sql.DB, query string) ([]AgentReferenceOption, error) {
	items := []AgentReferenceOption{}
	sources := []struct{ kind, statement string }{
		{"mail", `SELECT id,account_id,subject,coalesce(nullif(sender_name,''),sender_email) FROM messages
   WHERE ?1='' OR instr(lower(subject||' '||sender_name||' '||sender_email),lower(?1))>0 ORDER BY received_at DESC,id LIMIT 8`},
		{"attachment", `SELECT a.id,m.account_id,a.filename,m.subject FROM attachments a JOIN messages m ON m.id=a.message_id
   WHERE (?1='' AND a.is_inline=0) OR (?1<>'' AND instr(lower(a.filename),lower(?1))>0) ORDER BY m.received_at DESC,a.id LIMIT 8`},
		{"contact", `SELECT id,'',coalesce(nullif(name,''),email),email FROM contacts
   WHERE ?1='' OR instr(lower(name||' '||email||' '||company),lower(?1))>0 ORDER BY last_contact_at DESC,id LIMIT 5`},
		{"draft", `SELECT id,account_id,subject,'' FROM drafts WHERE ?1='' OR instr(lower(subject),lower(?1))>0 ORDER BY updated_at DESC,id LIMIT 4`},
		{"calendar", `SELECT uid,account_id,title,strftime('%Y-%m-%d %H:%M',start_at/1000,'unixepoch','localtime') FROM calendar_events
   WHERE ?1='' OR instr(lower(title||' '||location),lower(?1))>0 ORDER BY abs(start_at-unixepoch()*1000),uid LIMIT 6`},
	}
	for _, source := range sources {
		rows, err := db.QueryContext(ctx, source.statement, query)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			item := AgentReferenceOption{Kind: source.kind}
			if err := rows.Scan(&item.ID, &item.AccountID, &item.Label, &item.Detail); err != nil {
				rows.Close()
				return nil, err
			}
			item.Label = strings.TrimSpace(item.Label)
			item.Detail = strings.TrimSpace(item.Detail)
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	return items, nil
}

func (s *AgentService) SteerWithReferences(ctx context.Context, turnID, text string, snapshot mcpserver.WorkspaceContextDTO) error {
	if strings.TrimSpace(text) == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 16000 {
		return apperr.New(apperr.CodeInvalidInput, "请输入 1 至 16000 个字符的补充指令")
	}
	if err := snapshot.Validate(); err != nil {
		return err
	}
	session, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	if snapshot.ProfileID != session.Meta.ID {
		return apperr.New(apperr.CodeMcpProfileInactive, "工作空间已切换")
	}
	for _, ref := range snapshot.References {
		if ref.Kind == "upload" {
			return apperr.New(apperr.CodeInvalidInput, "运行中的补充指令不支持上传文件，请在下一轮发送")
		}
	}
	return s.SteerTurn(ctx, turnID, mcpserver.PromptWithReferences(text, snapshot.References))
}
