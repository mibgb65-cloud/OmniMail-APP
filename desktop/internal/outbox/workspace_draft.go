package outbox

import (
	"database/sql"
	"html"
	"strings"

	"omnimail/internal/apperr"
)

// AgentBodyHTML 将智能体提交的纯文本转为写信窗口可用的段落，入队前按同一规则核对。
func AgentBodyHTML(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	normalized := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	var b strings.Builder
	for _, blk := range strings.Split(normalized, "\n\n") {
		b.WriteString("<p>")
		b.WriteString(strings.ReplaceAll(html.EscapeString(blk), "\n", "<br/>"))
		b.WriteString("</p>")
	}
	return b.String()
}

// 写入和删除都在同一事务内复核用户看到的版本，避免等待期间覆盖另一处编辑。
func CheckWorkspaceDraft(tx *sql.Tx, id, version string) error {
	if err := checkDraftAvailable(tx, id); err != nil {
		return err
	}
	draft, err := GetDraft(tx, id)
	if err != nil || DraftVersion(draft) != version {
		return errApprovalChanged
	}
	return nil
}

// 撤回仍需读取原草稿。排队期间禁止覆盖或删除它。
func checkDraftAvailable(tx *sql.Tx, id string) error {
	var pending bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM outbox_jobs WHERE draft_id=? AND (state<>'canceled' OR last_error=?))`, id, apperr.CodeDraftRestoreFailed).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return apperr.New(apperr.CodeInvalidInput, "这封邮件已加入发件箱，请先撤销发送")
	}
	return nil
}

// 普通写信窗口也可能仍打开着撤销前的副本。草稿恢复完成前延后保存和删除，允许正常投递后的清理。
func checkDraftRestoration(tx *sql.Tx, id string) error {
	var pending bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM outbox_jobs WHERE draft_id=? AND state='canceled' AND last_error=?)`, id, apperr.CodeDraftRestoreFailed).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return apperr.New(apperr.CodeInvalidInput, "草稿正在恢复，请先重试撤销发送")
	}
	return nil
}

func UpdateWorkspaceDraft(db *sql.DB, draft ComposeDraftState, version string) (ComposeDraftState, error) {
	return saveWithUpdate(db, draft, func(tx *sql.Tx, saved ComposeDraftState) error {
		return CheckWorkspaceDraft(tx, saved.ID, version)
	})
}

func DeleteWorkspaceDraft(db *sql.DB, id, version string) error {
	if version == "" {
		return errApprovalChanged
	}
	return deleteDraft(db, id, version)
}

func DeleteDraft(db *sql.DB, draftID string) error {
	return deleteDraft(db, draftID, "")
}

func deleteDraft(db *sql.DB, draftID, version string) error {
	id := strings.TrimPrefix(strings.TrimSpace(draftID), "draftmsg-")
	if id == "" {
		return apperr.New(apperr.CodeInvalidInput, "草稿 ID 不能为空")
	}
	msgID := DraftMessageID(id)
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if version != "" {
		if err = CheckWorkspaceDraft(tx, id, version); err != nil {
			return err
		}
	} else if err = checkDraftRestoration(tx, id); err != nil {
		return err
	}
	for _, step := range []struct{ query, id string }{
		{`DELETE FROM messages_fts WHERE message_id=?`, msgID},
		{`DELETE FROM messages WHERE id=?`, msgID},
		{`DELETE FROM threads WHERE id=?`, "thr-" + msgID},
		{`DELETE FROM draft_inline_images WHERE draft_id=?`, id},
		{`DELETE FROM drafts WHERE id=?`, id},
	} {
		if _, err = tx.Exec(step.query, step.id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
