package omniagent

import (
	"path/filepath"

	"omnimail/internal/ai"
)

func (rt Runtime) title(src Source) string {
	var label string
	switch src.Kind {
	case "mail":
		_ = rt.Session.DB.QueryRow(`SELECT subject FROM messages WHERE id=?`, src.ID).Scan(&label)
	case "attachment":
		_ = rt.Session.DB.QueryRow(`SELECT filename FROM attachments WHERE id=?`, src.ID).Scan(&label)
	case "knowledge":
		label = filepath.Base(src.ID)
	case "upload":
		label = src.Name
	case "calendar":
		label = "日程"
	case "contact":
		label = "联系人姓名、公司及分组"
	case "draft":
		label = "草稿"
	}
	return clip(ai.RedactOutgoingPrompt(label), 90)
}
