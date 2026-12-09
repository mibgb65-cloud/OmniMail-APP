package jmap

import (
	"context"
	"encoding/json"
	"strings"
)

type MailboxList struct {
	State string    `json:"state"`
	List  []Mailbox `json:"list"`
}

func (c *Client) DiscoverMailboxes(ctx context.Context) (MailboxList, error) {
	var data MailboxList
	const method = "Mailbox/get"
	r, err := c.Call(ctx, Request{[]string{Core, Mail}, []Invocation{
		invoke(method, "mailboxes", map[string]any{"accountId": c.AccountID()}),
	}})
	if err == nil {
		err = readMethod(r, method, "mailboxes", &data)
	}
	if err == nil && data.State == "" {
		err = errInvalidResponse
	}
	return data, err
}

type EmailList struct {
	State    string   `json:"state"`
	List     []Email  `json:"list"`
	NotFound []string `json:"notFound"`
}

type EmailPage struct {
	EmailList
	IDs        []string
	QueryState string
	Position   int
}

func (c *Client) QueryAndGetEmails(ctx context.Context, filter map[string]any, sort []map[string]any, position, limit int) (EmailPage, error) {
	var page EmailPage
	if limit < 1 {
		return page, errInvalidResponse
	}
	payload := map[string]any{"accountId": c.AccountID(), "position": position, "limit": min(limit, c.objectLimit("maxObjectsInGet"))}
	if len(filter) > 0 {
		payload["filter"] = filter
	}
	if len(sort) > 0 {
		payload["sort"] = sort
	}
	res, err := c.Call(ctx, Request{[]string{Core, Mail}, []Invocation{
		invoke("Email/query", "query", payload),
		invoke("Email/get", "emails", c.emailArgs("#ids", ResultReference{"query", "Email/query", "/ids"}, true)),
	}})
	if err != nil {
		return page, err
	}
	var query struct {
		IDs        []string `json:"ids"`
		QueryState string   `json:"queryState"`
		Position   int      `json:"position"`
	}
	if err := readMethod(res, "Email/query", "query", &query); err != nil {
		return page, err
	}
	page.IDs, page.QueryState, page.Position = query.IDs, query.QueryState, query.Position
	err = readMethod(res, "Email/get", "emails", &page.EmailList)
	if err == nil && (page.QueryState == "" || len(page.IDs) > limit || !matchesRequestedEmails(page.IDs, page.EmailList)) {
		err = errInvalidResponse
	}
	return page, err
}

func (c *Client) objectLimit(name string) int {
	// Core 含字符串数组等其他能力字段；单独解析需要的数值。
	var objects map[string]json.RawMessage
	if json.Unmarshal(c.Session.Capabilities[Core], &objects) == nil {
		var n int
		if json.Unmarshal(objects[name], &n) == nil && n > 0 {
			return min(n, 500)
		}
	}
	return 500
}

func (c *Client) GetEmails(ctx context.Context, ids []string, full bool) (EmailList, error) {
	var list EmailList
	// 空数组可以获取 state，不能用 null（null 表示拉取所有邮件）。
	if ids == nil {
		ids = []string{}
	}
	batchSize := c.objectLimit("maxObjectsInGet")
	if full {
		batchSize = min(batchSize, 20)
	}
	for {
		n := min(batchSize, len(ids))
		var batch EmailList
		res, err := c.Call(ctx, Request{[]string{Core, Mail}, []Invocation{
			invoke("Email/get", "emails", c.emailArgs("ids", ids[:n], full)),
		}})
		if err != nil {
			return EmailList{}, err
		}
		if err := readMethod(res, "Email/get", "emails", &batch); err != nil {
			return EmailList{}, err
		}
		if !matchesRequestedEmails(ids[:n], batch) {
			return EmailList{}, errInvalidResponse
		}
		list.State = batch.State
		list.List = append(list.List, batch.List...)
		list.NotFound = append(list.NotFound, batch.NotFound...)
		ids = ids[n:]
		if len(ids) == 0 {
			return list, nil
		}
	}
}

func matchesRequestedEmails(ids []string, list EmailList) bool {
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" {
			return false
		}
		wanted[id] = true
	}
	take := func(id string) bool {
		found := wanted[id]
		delete(wanted, id)
		return found
	}
	for _, email := range list.List {
		if !take(email.ID) {
			return false
		}
	}
	for _, id := range list.NotFound {
		if !take(id) {
			return false
		}
	}
	return list.State != "" && len(wanted) == 0
}

func (c *Client) emailArgs(key string, value any, full bool) map[string]any {
	args := map[string]any{"accountId": c.AccountID(), key: value}
	if !full {
		args["properties"] = []string{"id", "mailboxIds", "keywords"}
		return args
	}
	args["properties"] = strings.Fields("id blobId threadId mailboxIds keywords size receivedAt sentAt messageId inReplyTo references from to cc bcc replyTo subject preview textBody htmlBody bodyValues attachments bodyStructure")
	args["bodyProperties"] = strings.Fields("partId blobId cid disposition name type size subParts")
	args["fetchTextBodyValues"] = true
	args["fetchHTMLBodyValues"] = true
	args["maxBodyValueBytes"] = 256 << 10
	return args
}
