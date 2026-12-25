package mcpserver

import (
	"context"
	"encoding/json"
	"errors"

	"omnimail/internal/ai"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

// 调用方只传入已选且按本次操作授权的资源。只返回文字，排除路径和文件元数据。
func (m *Manager) ReadOmniMaterial(ctx context.Context, sess *profilemgr.Session, kind, id, account, version string) (string, string, error) {
	guard := &GuardContext{projectMaterial: ai.RedactOutgoingPrompt, Ctx: ctx, Session: sess, Client: ClientKeyDTO{ID: "omni", Name: "Omni AI", AllowedAccountIDs: []string{account}}}
	raw, _ := json.Marshal(map[string]any{"attachmentId": id, "path": id, "mode": "text", "limit": 32000, "version": version})
	var out toolOutcome
	var err error
	switch kind {
	case "attachment":
		out, err = m.toolReadAttachment(guard, raw)
	case "knowledge":
		out, err = m.toolReadKnowledgeFile(guard, raw)
	default:
		return "", "", errors.New("不支持的资料类型")
	}
	if err != nil {
		return "", "", err
	}
	result, ok := out.Data.(materialResult)
	if !ok {
		return "", "", errors.New("文件没有可用文字")
	}
	text, _ := result.Data["text"].(string)
	if result.Data["hasMore"] == true {
		text += "\n[仅提供文件的部分内容]"
	}
	hash, _ := result.Data["contentSha256"].(string)
	return text, hash, nil
}

func omniMaterialSource(name string, data map[string]any) *omniagent.WorkspaceFile {
	file := &omniagent.WorkspaceFile{Kind: name, Version: strField(data, "contentSha256"), ID: strField(data, "attachmentId")}
	switch name {
	case "read_knowledge_file":
		file.ID = strField(data, "path")
	case "read_attachment":
		file.Parent = strField(data, "mailId")
	case "read_draft_attachment":
		file.Parent = strField(data, "draftId")
	default:
		return nil
	}
	return file
}
