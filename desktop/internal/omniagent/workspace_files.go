package omniagent

import (
	"context"
	"os"

	"omnimail/internal/config"
	"omnimail/internal/outbox"
)

// 只记录工作空间内的定位信息与内容指纹。正文和草稿附件的本机路径不进检查点。
type WorkspaceFile struct {
	Kind, ID, Parent, Version string
}

func (rt Runtime) checkWorkspaceFile(ctx context.Context, db sourceDB, s config.AppSettings, file WorkspaceFile) error {
	if file.ID == "" || file.Version == "" {
		return ErrScope
	}
	if file.Kind == "read_knowledge_file" {
		current, err := knowledgeVersion(ctx, s.AgentKnowledgeDir, file.ID)
		if err != nil || current != file.Version {
			return ErrScope
		}
		return nil
	}
	var path string
	switch file.Kind {
	case "read_attachment":
		var hash string
		err := db.QueryRowContext(ctx, `SELECT blob_sha256 FROM attachments WHERE id=? AND message_id=?`, file.ID, file.Parent).Scan(&hash)
		if err != nil || hash != file.Version || rt.Session.Blobs == nil {
			return ErrScope
		}
		path, err = rt.Session.Blobs.AttachmentPath(hash)
		if err != nil {
			return ErrScope
		}
	case "read_draft_attachment":
		draft, err := outbox.GetDraft(db, file.Parent)
		if err != nil {
			return ErrScope
		}
		for _, attachment := range draft.Attachments {
			if attachment.ID == file.ID {
				path = attachment.FilePath
				break
			}
		}
	default:
		return ErrScope
	}
	f, err := os.Open(path)
	if err != nil {
		return ErrScope
	}
	defer f.Close()
	current, err := fileVersion(ctx, f)
	if err != nil || current != file.Version {
		return ErrScope
	}
	return nil
}
