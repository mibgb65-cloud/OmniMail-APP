package chatview

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"omnimail/internal/search"
)

func loadPageBodies(db *sql.DB, msgs []rawChatMsg) error {
	if len(msgs) == 0 {
		return nil
	}
	ids := make([]string, len(msgs))
	index := make(map[string]int, len(msgs))
	for i, m := range msgs {
		ids[i], index[m.id] = m.id, i
	}
	rows, err := db.Query(`SELECT m.id,m.body_text,m.body_html_sanitized,m.security_json,m.has_remote_images,m.remote_images_allowed,m.meeting_invite_json
		FROM json_each(?) j CROSS JOIN messages m ON m.id=j.value`, jsonValues(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, text, html, sec, invite string
		var remImg, remAllow int
		if err := rows.Scan(&id, &text, &html, &sec, &remImg, &remAllow, &invite); err != nil {
			return err
		}
		m := &msgs[index[id]]
		m.bodyText, m.bodyHTML, m.secJSON, m.remImg, m.remAllow = text, html, sec, remImg, remAllow
		m.meetingJSON = invite
	}
	return rows.Err()
}

func queryOutboxMeta(db *sql.DB, msgs []rawChatMsg) (map[string]outboxBubbleMeta, error) {
	var ids []string
	for _, m := range msgs {
		if m.folder == "outbox" || m.folder == "scheduled" {
			ids = append(ids, m.id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := db.Query(`SELECT j.message_id,j.id,j.state,j.not_before_at,j.last_error
		FROM outbox_jobs j WHERE j.message_id IN (SELECT value FROM json_each(?)) ORDER BY j.rowid`, jsonValues(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]outboxBubbleMeta, len(ids))
	for rows.Next() {
		var id string
		var m outboxBubbleMeta
		if err := rows.Scan(&id, &m.jobID, &m.state, &m.notBeforeMs, &m.lastErr); err != nil {
			return nil, err
		}
		if _, seen := out[id]; !seen {
			out[id] = m
		}
	}
	return out, rows.Err()
}

const minInlineChatImageBytes = 8 * 1024

func queryConversationAttachments(db *sql.DB, allMsgs, pageMsgs []rawChatMsg) (map[string][]search.AttachmentDTO, error) {
	seenID := make(map[string]struct{}, len(pageMsgs)+16)
	var ids, draftIDs []string
	addID := func(id string) {
		if _, ok := seenID[id]; !ok && id != "" {
			seenID[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	for _, m := range allMsgs {
		if m.hasAtt != 0 {
			addID(m.id)
		}
		if strings.HasPrefix(m.id, "outmsg-") {
			draftIDs = append(draftIDs, m.id)
		}
	}
	for _, m := range pageMsgs {
		addID(m.id)
	}
	out := make(map[string][]search.AttachmentDTO)
	if len(ids)+len(draftIDs) == 0 {
		return out, nil
	}
	// 除常规附件外，提取 ≥8KB 的正文内联图片（过滤签名微徽标与追踪像素）；排队邮件回退读取源草稿。
	rows, err := db.Query(`SELECT a.message_id,a.id,a.filename,a.ext,a.size_bytes,a.kind,a.status,a.preview_text,'',a.rowid
		FROM json_each(?) ids CROSS JOIN attachments a ON a.message_id=ids.value
		WHERE a.is_inline=0 OR (a.is_inline=1 AND a.kind='image' AND a.size_bytes>=?)
		UNION ALL
		SELECT j.message_id,'','','',0,'','','',d.attachments_json,j.rowid
		FROM outbox_jobs j JOIN drafts d ON d.id=j.draft_id
		WHERE j.message_id IN (SELECT value FROM json_each(?))
			AND NOT EXISTS(SELECT 1 FROM attachments a WHERE a.message_id=j.message_id AND a.is_inline=0)
		ORDER BY 1,10`, jsonValues(ids), minInlineChatImageBytes, jsonValues(draftIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, draftJSON string
		var rowID int64
		var a search.AttachmentDTO
		if err := rows.Scan(&id, &a.ID, &a.Name, &a.Ext, &a.SizeBytes, &a.Kind, &a.Status, &a.PreviewSummary, &draftJSON, &rowID); err != nil {
			return nil, err
		}
		if a.ID == "" {
			if _, seen := out[id]; !seen {
				out[id] = decodeDraftAttachments(draftJSON)
			}
			continue
		}
		if strings.TrimSpace(a.Name) == "" {
			ext := a.Ext
			if ext == "" {
				ext = "png"
			}
			a.Name = "正文截图." + ext
		}
		a.SizeText = formatChatBytes(a.SizeBytes)
		if a.Status == "ready" {
			a.PreviewURL = "/omnimail-attachment/" + url.PathEscape(a.ID)
		}
		out[id] = append(out[id], a)
	}
	return out, rows.Err()
}

func decodeDraftAttachments(rawJSON string) []search.AttachmentDTO {
	var input []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		SizeText  string `json:"sizeText"`
		SizeBytes int64  `json:"sizeBytes"`
	}
	if json.Unmarshal([]byte(rawJSON), &input) != nil {
		return nil
	}
	out := make([]search.AttachmentDTO, 0, len(input))
	for _, r := range input {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(r.Name)), ".")
		sz := r.SizeText
		if sz == "" {
			sz = formatChatBytes(r.SizeBytes)
		}
		out = append(out, search.AttachmentDTO{
			ID: r.ID, Name: r.Name, Ext: ext, SizeBytes: r.SizeBytes, SizeText: sz, Kind: ext, Status: "ready",
		})
	}
	return out
}

func formatChatBytes(b int64) string {
	if b >= 1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	}
	if b >= 1024 {
		return fmt.Sprintf("%d KB", (b+512)/1024)
	}
	return fmt.Sprintf("%d B", b)
}
