package jmap

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"omnimail/internal/apperr"
)

func (c *Client) ResolveIdentity(ctx context.Context, fromEmail string) (string, error) {
	if !c.CanSubmit() {
		return "", apperr.New(apperr.CodeJMAPCapabilityMissing, "服务器未提供 JMAP Submission 发信能力")
	}
	r, err := c.Call(ctx, Request{[]string{Core, Mail, Submission}, []Invocation{
		invoke("Identity/get", "identity", map[string]any{"accountId": c.SubmissionAccountID()}),
	}})
	if err != nil {
		return "", err
	}
	var result struct{ List []Identity }
	if err := readMethod(r, "Identity/get", "identity", &result); err != nil {
		return "", err
	}
	for _, ident := range result.List {
		if ident.ID != "" && strings.EqualFold(ident.Email, fromEmail) {
			return ident.ID, nil
		}
	}
	for _, ident := range result.List {
		if ident.ID != "" {
			return ident.ID, nil
		}
	}
	return "", apperr.New(apperr.CodeJMAPCapabilityMissing, "服务器没有可用的 JMAP 发件身份")
}

type SendResult struct {
	EmailID    string
	IdentityID string
}

func (c *Client) SendRawEML(ctx context.Context, rawEML []byte, fromEmail string, rcptEmails []string, sentMailboxID, draftsMailboxID, identityID string) (SendResult, error) {
	var result SendResult
	if !c.CanSubmit() || c.AccountID() != c.SubmissionAccountID() {
		return result, apperr.New(apperr.CodeJMAPCapabilityMissing, "服务器没有可用于当前邮箱的 JMAP 发信账户")
	}
	if len(rawEML) == 0 || len(rcptEmails) == 0 || sentMailboxID == "" {
		return result, apperr.New(apperr.CodeInvalidInput, "JMAP 发信缺少邮件内容、收件人或已发送文件夹")
	}
	if identityID == "" {
		var err error
		identityID, err = c.ResolveIdentity(ctx, fromEmail)
		if err != nil {
			return result, err
		}
	}
	if draftsMailboxID == "" {
		draftsMailboxID = sentMailboxID
	}
	result.IdentityID = identityID
	blobID, err := c.UploadBlob(ctx, c.AccountID(), "message/rfc822", bytes.NewReader(rawEML))
	if err != nil {
		return result, err
	}
	envelope := Envelope{MailFrom: EnvelopeAddress{fromEmail}, RcptTo: make([]EnvelopeAddress, 0, len(rcptEmails))}
	for _, recipient := range rcptEmails {
		envelope.RcptTo = append(envelope.RcptTo, EnvelopeAddress{recipient})
	}
	patch := map[string]any{PatchKey("keywords", "$draft"): nil}
	if draftsMailboxID != sentMailboxID {
		patch[PatchKey("mailboxIds", draftsMailboxID)] = nil
		patch[PatchKey("mailboxIds", sentMailboxID)] = true
	}
	res, err := c.Call(ctx, Request{[]string{Core, Mail, Submission}, []Invocation{
		invoke("Email/import", "import", map[string]any{
			"accountId": c.AccountID(),
			"emails": map[string]any{"draft": map[string]any{
				"blobId": blobID, "mailboxIds": map[string]bool{draftsMailboxID: true},
				"keywords": map[string]bool{"$draft": true, "$seen": true},
			}},
		}),
		invoke("EmailSubmission/set", "submit", map[string]any{
			"accountId": c.SubmissionAccountID(),
			// 创建 ID 可由同一个请求内的后续方法引用；不能把纯字符串结果引用写成整个 create 对象。
			"create":               map[string]EmailSubmission{"submission": {identityID, "#draft", envelope}},
			"onSuccessUpdateEmail": map[string]any{"#submission": patch},
		}),
	}})
	if err != nil {
		if code := apperr.CodeOf(err); code == apperr.CodeAuthExpired || code == apperr.CodeProxyUnreachable || errors.Is(err, context.Canceled) {
			return result, err
		}
		// 服务端可能已发出邮件但响应丢失，不允许本地队列自动重试并重复投递。
		return result, apperr.New(apperr.CodeDeliveryUnconfirmed, "JMAP 发信结果未知，请先检查已发送文件夹")
	}
	var submission struct {
		Created    map[string]struct{ ID string }
		NotCreated map[string]SetFailure
	}
	if err := readMethod(res, "EmailSubmission/set", "submit", &submission); err != nil {
		if err == errInvalidResponse {
			return result, apperr.New(apperr.CodeDeliveryUnconfirmed, "JMAP 发信结果未知，请先检查已发送文件夹")
		}
		return result, err
	}
	if submission.Created["submission"].ID == "" {
		if rejected, ok := submission.NotCreated["submission"]; ok {
			return result, methodError(rejected.Type)
		}
		return result, apperr.New(apperr.CodeDeliveryUnconfirmed, "JMAP 发信结果未知，请先检查已发送文件夹")
	}
	var imported struct {
		Created map[string]struct{ ID string }
	}
	if readMethod(res, "Email/import", "import", &imported) == nil {
		result.EmailID = imported.Created["draft"].ID
	}
	return result, nil
}
