package mcpserver

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func knowledgeRoot(gctx *GuardContext) (*os.Root, error) {
	settings := config.LoadProfileSettings(gctx.Session.ProfileDir)
	path, err := config.ValidateAgentKnowledgeDir(settings.AgentKnowledgeDir)
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, apperr.New(apperr.CodeNotFound, "当前工作空间尚未绑定资料库文件夹")
	}
	return os.OpenRoot(path)
}

func (m *Manager) toolListKnowledgeFiles(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var input struct {
		readPageInput
		Directory string `json:"directory"`
		Query     string `json:"query"`
	}
	if json.Unmarshal(raw, &input) != nil || !validInputText(input.Directory, 4096) || !validInputText(input.Query, 256) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "资料库查询参数无效")
	}
	if input.PageSize == 0 {
		input.PageSize = 50
	}
	if input.PageSize < 1 || input.PageSize > 100 {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "单页数量应为 1 至 100")
	}
	root, err := knowledgeRoot(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	defer root.Close()
	directory := filepath.Clean(firstNonEmpty(input.Directory, "."))
	folder, err := root.Open(directory)
	if err != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "资料库文件夹不存在或超出绑定范围")
	}
	defer folder.Close()
	entries, err := folder.ReadDir(-1)
	if err != nil {
		return toolOutcome{}, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	after := ""
	if input.Cursor != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(input.Cursor)
		if err != nil {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "资料库游标无效")
		}
		prefix := directory + "\x00"
		if !strings.HasPrefix(string(decoded), prefix) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "资料库游标与文件夹不匹配")
		}
		after = strings.TrimPrefix(string(decoded), prefix)
	}
	items := []map[string]any{}
	cursor := ""
	for _, entry := range entries {
		if err := gctx.context().Err(); err != nil {
			return toolOutcome{}, err
		}
		if entry.Name() <= after || !strings.Contains(strings.ToLower(entry.Name()), strings.ToLower(input.Query)) {
			continue
		}
		if len(items) == input.PageSize {
			cursor = base64.RawURLEncoding.EncodeToString([]byte(directory + "\x00" + items[len(items)-1]["name"].(string)))
			break
		}
		info, err := entry.Info()
		if err != nil {
			return toolOutcome{}, err
		}
		items = append(items, map[string]any{"name": entry.Name(), "path": filepath.ToSlash(filepath.Join(directory, entry.Name())), "directory": entry.IsDir(), "sizeBytes": info.Size(), "modifiedAtMs": info.ModTime().UnixMilli()})
	}
	return toolOutcome{Data: map[string]any{"items": items, "nextCursor": cursor, "hasMore": cursor != ""}, Summary: fmt.Sprintf("浏览资料库 · %d 项", len(items))}, nil
}

func (m *Manager) toolReadKnowledgeFile(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	input, err := parseMaterialInput(raw)
	if err != nil {
		return toolOutcome{}, err
	}
	if input.Path == "" || !validInputText(input.Path, 4096) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "资料库文件相对路径无效")
	}
	root, err := knowledgeRoot(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	defer root.Close()
	source, err := root.Open(input.Path)
	if err != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "资料库文件不存在或超出绑定范围")
	}
	defer source.Close()
	result, err := readMaterialFile(gctx, filepath.Base(input.Path), mime.TypeByExtension(filepath.Ext(input.Path)), source, input)
	if err != nil {
		return toolOutcome{}, err
	}
	result.Data["path"] = filepath.ToSlash(input.Path)
	return toolOutcome{Data: result, Summary: "读取资料库文件 · " + fmt.Sprint(result.Data["kind"])}, nil
}
