package omniagent

import (
	"context"
	"encoding/json"

	"omnimail/internal/ai"
)

// 重新打开会话时，预览必须仍然属于当前步骤且通过完整的资料核验。
func (rt Runtime) CanRestorePreview(ctx context.Context, id string, seq int) bool {
	r, err := Load(rt.Session.DB, id)
	if err != nil || r.Status != "running" || r.Seq != seq {
		return false
	}
	_, _, err = rt.settings(ctx, r)
	return err == nil
}

func (r *Run) streamMailRefs() string {
	var refs []Source
	for i, ref := range r.Sources {
		if ref.Kind == "mail" {
			r.applyMatch(&ref, r.Progress.Sources[i].Ref)
		}
		if ref.Kind == "attachment" && ref.BlobHash == "" {
			ref.BlobHash = r.Materials[r.Progress.Sources[i].Ref]
		}
		if ref.Kind == "mail" || ref.Kind == "attachment" {
			refs = append(refs, ref)
		}
	}
	refs = append(refs, r.Extra...)
	if len(refs) == 0 {
		return ""
	}
	data, _ := json.Marshal(refs)
	return string(data)
}

// 每次推送前统一检查共享权限、邮件所在文件夹和安全状态。完整正文、文件和
// 问答历史在请求前后核验，避免每个分片都重读长对话或计算大文件指纹。
func (rt Runtime) canStream(ctx context.Context, r *Run, refs string) bool {
	if _, _, err := rt.currentScope(r); err != nil || ctx.Err() != nil {
		return false
	}
	if refs == "" {
		return true
	}
	rows, err := rt.Session.DB.QueryContext(ctx, `SELECT m.folder, m.security_json, m.ai_blocked FROM json_each(?) ref
		LEFT JOIN attachments a ON json_extract(ref.value,'$.Kind')='attachment' AND a.id=json_extract(ref.value,'$.ID')
			AND coalesce(a.blob_sha256,'')=coalesce(json_extract(ref.value,'$.BlobHash'),'')
		LEFT JOIN messages m ON m.account_id=json_extract(ref.value,'$.Account') AND m.id=CASE json_extract(ref.value,'$.Kind')
			WHEN 'mail' THEN json_extract(ref.value,'$.ID') ELSE a.message_id END
			AND CASE WHEN json_extract(ref.value,'$.MatchFolder') IS NOT NULL THEN
                m.folder=json_extract(ref.value,'$.MatchFolder') AND m.received_at=coalesce(json_extract(ref.value,'$.MatchTime'),0)
            WHEN json_extract(ref.value,'$.MatchTime') IS NOT NULL THEN
                m.received_at=json_extract(ref.value,'$.MatchTime') AND m.folder NOT IN ('drafts','outbox')
            ELSE 1 END`, refs)
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var folder, security string
		var blocked bool
		if rows.Scan(&folder, &security, &blocked) != nil || ai.ClassifyMailAccess(folder, security, blocked).Tier == ai.SensitiveHard {
			return false
		}
	}
	return rows.Err() == nil && ctx.Err() == nil
}
