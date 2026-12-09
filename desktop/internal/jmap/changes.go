package jmap

import (
	"context"
	"slices"
	"strings"
)

type Changes struct {
	OldState       string   `json:"oldState"`
	NewState       string   `json:"newState"`
	HasMoreChanges bool     `json:"hasMoreChanges"`
	Created        []string `json:"created"`
	Updated        []string `json:"updated"`
	Destroyed      []string `json:"destroyed"`
}

type ChangePage struct {
	Mailbox Changes
	Email   Changes
	Created EmailList
	Updated EmailList
}

func (c *Client) ChangesAndSync(ctx context.Context, sinceEmailState, sinceMailboxState string) (ChangePage, error) {
	var page ChangePage
	res, err := c.Call(ctx, Request{[]string{Core, Mail}, []Invocation{
		invoke("Mailbox/changes", "mb", map[string]any{"accountId": c.AccountID(), "sinceState": sinceMailboxState, "maxChanges": 500}),
		invoke("Email/changes", "em", map[string]any{"accountId": c.AccountID(), "sinceState": sinceEmailState, "maxChanges": 500}),
	}})
	if err != nil {
		return page, err
	}
	if err := readMethod(res, "Mailbox/changes", "mb", &page.Mailbox); err != nil {
		return page, err
	}
	if err := readMethod(res, "Email/changes", "em", &page.Email); err != nil {
		return page, err
	}
	if !validChanges(page.Email, sinceEmailState) || !validChanges(page.Mailbox, sinceMailboxState) {
		return page, errInvalidResponse
	}
	if len(page.Email.Created) > 0 {
		page.Created, err = c.GetEmails(ctx, page.Email.Created, true)
		if err != nil {
			return page, err
		}
	}
	if len(page.Email.Updated) > 0 {
		page.Updated, err = c.GetEmails(ctx, page.Email.Updated, false)
	}
	return page, err
}

func validChanges(ch Changes, since string) bool {
	return ch.OldState == since && ch.NewState != "" &&
		(!ch.HasMoreChanges || ch.NewState != since) &&
		len(ch.Created)+len(ch.Updated)+len(ch.Destroyed) <= 500
}

type SetFailure struct {
	Type string `json:"type"`
}

type SetResult struct {
	Updated      map[string]any        `json:"updated"`
	Destroyed    []string              `json:"destroyed"`
	NotUpdated   map[string]SetFailure `json:"notUpdated"`
	NotDestroyed map[string]SetFailure `json:"notDestroyed"`
}

func (r SetResult) Succeeded(id string, destroy bool) bool {
	if destroy {
		return slices.Contains(r.Destroyed, id) || r.NotDestroyed[id].Type == "notFound"
	}
	_, ok := r.Updated[id]
	return ok || r.NotUpdated[id].Type == "notFound"
}

func (c *Client) SetEmails(ctx context.Context, updates map[string]map[string]any, destroy []string) (SetResult, error) {
	var data SetResult
	args := map[string]any{"accountId": c.AccountID()}
	if len(updates) > 0 {
		args["update"] = updates
	}
	if len(destroy) > 0 {
		args["destroy"] = destroy
	}
	if len(updates)+len(destroy) > c.objectLimit("maxObjectsInSet") {
		return data, methodError("tooManyObjects")
	}
	res, err := c.Call(ctx, Request{[]string{Core, Mail}, []Invocation{invoke("Email/set", "set", args)}})
	if err == nil {
		err = readMethod(res, "Email/set", "set", &data)
	}
	return data, err
}

func (c *Client) SetLimit() int { return c.objectLimit("maxObjectsInSet") }

func PatchKey(property, key string) string {
	return property + "/" + strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}
