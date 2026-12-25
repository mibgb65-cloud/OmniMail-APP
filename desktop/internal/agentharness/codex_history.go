package agentharness

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode"
)

// 仅提取对话文本。原始工具参数、技能内容和运行环境信息不进入历史视图。
type HistoryEntry struct {
	ID   string `json:"id"`
	Role string `json:"role"`
	Text string `json:"text"`
}

type CodexHistoryPage struct {
	Entries    []HistoryEntry `json:"entries"`
	NextCursor string         `json:"nextCursor"`
}

type historyTurn struct {
	ID    string
	Items []struct {
		Type, ID, Text string
		Content        []struct{ Type, Text string }
	}
}

func (d *CodexDriver) History(ctx context.Context, req TurnRequest, cursor string) (CodexHistoryPage, error) {
	var page CodexHistoryPage
	if req.RemoteSessionID == "" || len(cursor) > 4096 || strings.IndexFunc(cursor, unicode.IsControl) >= 0 {
		return page, ErrProtocolFailed
	}
	err := d.withWorkspace(ctx, req.CredentialMode, req.ProfileDir, req.KnowledgeDir, func(rpc *stdioRPC, _ string) error {
		var err error
		page, err = readCodexHistory(rpc, req.RemoteSessionID, cursor)
		return err
	})
	return page, err
}

func readCodexHistory(rpc *stdioRPC, id, cursor string) (CodexHistoryPage, error) {
	const pageSize = 12
	page := CodexHistoryPage{Entries: []HistoryEntry{}}
	var meta struct {
		Thread struct {
			ID, HistoryMode string
			Turns           []historyTurn
		}
	}
	read := func(include bool) error {
		if err := rpc.call("thread/read", map[string]any{"threadId": id, "includeTurns": include}, false, &meta, nil); err != nil {
			return err
		}
		if meta.Thread.ID != id {
			return ErrProtocolFailed
		}
		return nil
	}
	if err := read(false); err != nil {
		return page, err
	}
	if meta.Thread.HistoryMode == "paginated" {
		params := map[string]any{"threadId": id, "limit": pageSize, "sortDirection": "desc", "itemsView": "full"}
		if cursor != "" {
			params["cursor"] = cursor
		}
		var result struct {
			Data       []historyTurn
			NextCursor string
		}
		if err := rpc.call("thread/turns/list", params, false, &result, nil); err != nil {
			return page, err
		}
		if cursor != "" && cursor == result.NextCursor {
			return page, errors.New("Codex 返回了重复的历史记录，请稍后重试")
		}
		for i := len(result.Data) - 1; i >= 0; i-- {
			page.appendTurn(result.Data[i])
		}
		page.NextCursor = result.NextCursor
		return page, nil
	}
	if err := read(true); err != nil {
		return page, err
	}
	turns := meta.Thread.Turns
	end := len(turns)
	if cursor != "" {
		offset, err := strconv.Atoi(cursor)
		if err != nil || offset < 1 || offset > len(turns) {
			return page, ErrProtocolFailed
		}
		end = offset
	}
	start := max(0, end-pageSize)
	for _, turn := range turns[start:end] {
		page.appendTurn(turn)
	}
	if start > 0 {
		page.NextCursor = strconv.Itoa(start)
	}
	return page, nil
}

func (p *CodexHistoryPage) appendTurn(turn historyTurn) {
	for _, item := range turn.Items {
		entry := HistoryEntry{ID: turn.ID + "/" + item.ID}
		switch item.Type {
		case "userMessage":
			entry.Role = "user"
			var fragments []string
			for _, part := range item.Content {
				if part.Type == "text" {
					fragments = append(fragments, part.Text)
				}
			}
			entry.Text = strings.Join(fragments, "\n")
		case "agentMessage":
			entry.Role = "assistant"
			entry.Text = item.Text
		default:
			continue
		}
		if strings.TrimSpace(entry.Text) != "" {
			p.Entries = append(p.Entries, entry)
		}
	}
}
