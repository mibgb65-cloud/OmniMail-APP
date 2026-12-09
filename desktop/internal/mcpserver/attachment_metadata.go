package mcpserver

import "database/sql"

type mcpAttachmentMeta struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MimeType  string `json:"mimeType"`
	SizeBytes int64  `json:"sizeBytes"`
}

func queryAttachmentMimeMeta(db *sql.DB, msgID string) []mcpAttachmentMeta {
	rows, err := db.Query(`SELECT id, filename, mime_type, size_bytes FROM attachments WHERE message_id=? AND is_inline=0 ORDER BY rowid ASC`, msgID)
	if err != nil {
		return []mcpAttachmentMeta{}
	}
	defer rows.Close()
	out := make([]mcpAttachmentMeta, 0)
	for rows.Next() {
		var a mcpAttachmentMeta
		if rows.Scan(&a.ID, &a.Name, &a.MimeType, &a.SizeBytes) == nil {
			out = append(out, a)
		}
	}
	return out
}
