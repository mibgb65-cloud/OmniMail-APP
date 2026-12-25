package mcpserver

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/chatview"
)

func (m *Manager) toolListConversations(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var input struct {
		readPageInput
		Query     string `json:"query"`
		AccountID string `json:"accountId"`
	}
	if json.Unmarshal(raw, &input) != nil || !validInputText(input.Query, 256) || !validInputText(input.AccountID, 128) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "对话查询参数无效")
	}
	_, limit, err := readPageInput{PageSize: input.PageSize}.resolve("conversations")
	if err != nil {
		return toolOutcome{}, err
	}
	accounts, err := conversationAccounts(gctx, input.AccountID)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(accounts) == 0 {
		return toolOutcome{Data: map[string]any{"items": []any{}, "nextCursor": "", "hasMore": false}, Summary: "列出对话 · 0 项"}, nil
	}
	all, err := chatview.ListConversations(gctx.Session.DB, chatview.ChatConversationQuery{Keyword: input.Query, AccountIDs: accounts})
	if err != nil {
		return toolOutcome{}, err
	}
	sort.Slice(all.Items, func(i, j int) bool {
		a, b := all.Items[i], all.Items[j]
		if a.LastMsgAtUnixMs != b.LastMsgAtUnixMs {
			return a.LastMsgAtUnixMs > b.LastMsgAtUnixMs
		}
		return a.PeerKey < b.PeerKey
	})
	var after struct {
		Time                 int64
		Peer, Account, Query string
	}
	if input.Cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(input.Cursor)
		if err != nil || json.Unmarshal(raw, &after) != nil || after.Account != input.AccountID || after.Query != input.Query {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "对话分页游标无效")
		}
	}
	items := []chatview.ChatConversationItemDTO{}
	hasMore := false
	for _, item := range all.Items {
		if input.Cursor != "" && (item.LastMsgAtUnixMs > after.Time || (item.LastMsgAtUnixMs == after.Time && item.PeerKey <= after.Peer)) {
			continue
		}
		if len(items) == limit {
			hasMore = true
			break
		}
		items = append(items, item)
	}
	cursor := ""
	if hasMore {
		last := items[len(items)-1]
		encoded, _ := json.Marshal(map[string]any{"Time": last.LastMsgAtUnixMs, "Peer": last.PeerKey, "Account": input.AccountID, "Query": input.Query})
		cursor = base64.RawURLEncoding.EncodeToString(encoded)
	}
	return toolOutcome{Data: map[string]any{"items": items, "nextCursor": cursor, "hasMore": hasMore}, Summary: fmt.Sprintf("列出联系人对话 · %d 项", len(items))}, nil
}

func (m *Manager) toolGetConversation(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var input struct {
		PeerKey, AccountID, BeforeCursor string
		Limit                            int
	}
	if json.Unmarshal(raw, &input) != nil || input.PeerKey == "" || !validInputText(input.PeerKey, 4096) || !validInputText(input.AccountID, 128) || len(input.BeforeCursor) > 4096 || input.Limit < 0 || input.Limit > 100 {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "对话读取参数无效")
	}
	accounts, err := conversationAccounts(gctx, input.AccountID)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(accounts) == 0 {
		return toolOutcome{}, apperr.New(apperr.CodeNotFound, "当前工作空间没有可读取的邮箱对话")
	}
	if strings.TrimSpace(input.BeforeCursor) == "" && (gctx.InternalLease == nil || gctx.InternalLease.EngineName != "omni") {
		detail, err := chatview.GetConversationDetail(gctx.Session.DB, input.PeerKey, accounts, true)
		return toolOutcome{Data: detail, Summary: "读取联系人对话详情"}, err
	}
	page, err := chatview.GetConversationPage(gctx.Session.DB, chatview.ChatConversationPageQuery{PeerKey: input.PeerKey, AccountIDs: accounts, BeforeCursor: input.BeforeCursor, Limit: input.Limit}, true)
	return toolOutcome{Data: page, Summary: "续读联系人对话"}, err
}

func conversationAccounts(gctx *GuardContext, accountID string) ([]string, error) {
	all, allowed, err := resolveReadableAccounts(gctx)
	if err != nil {
		return nil, err
	}
	if accountID != "" {
		if _, ok := allowed[accountID]; !ok {
			return nil, apperr.New(apperr.CodeMcpForbidden, "该邮箱未授权读取")
		}
		return []string{accountID}, nil
	}
	ids := make([]string, 0, len(all))
	for _, account := range all {
		ids = append(ids, account.ID)
	}
	return ids, nil
}
