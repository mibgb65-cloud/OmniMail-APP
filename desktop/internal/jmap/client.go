package jmap

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"omnimail/internal/apperr"
)

type Client struct {
	http    *http.Client
	config  Config
	Session Session
	origin  *url.URL
}

func Connect(ctx context.Context, cfg Config) (*Client, error) {
	if err := ValidateConfig(cfg); err != nil {
		return nil, err
	}
	return connectWithHTTP(ctx, cfg, newHTTP(ctx, cfg))
}

func connectWithHTTP(ctx context.Context, cfg Config, client *http.Client) (*Client, error) {
	endpoint, err := DiscoverSessionURL(ctx, client, cfg.Email, cfg.SessionURL)
	if err != nil {
		client.CloseIdleConnections()
		return nil, err
	}
	c := &Client{http: client, config: cfg}
	c.Session, c.origin, err = fetchSession(ctx, client, endpoint, cfg)
	if err == nil {
		_, err = c.endpoint(c.Session.APIURL, nil)
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func (c *Client) AccountID() string { return c.Session.PrimaryAccounts[Mail] }

func (c *Client) SubmissionAccountID() string {
	mailID := c.AccountID()
	if c.Session.Accounts[mailID].AccountCapabilities[Submission] != nil {
		return mailID
	}
	return c.Session.PrimaryAccounts[Submission]
}

func (c *Client) CanSubmit() bool {
	id := c.SubmissionAccountID()
	acc := c.Session.Accounts[id]
	return id != "" && c.Session.Capabilities[Submission] != nil && acc.AccountCapabilities[Submission] != nil &&
		!acc.IsReadOnly && !c.Session.Accounts[c.AccountID()].IsReadOnly
}

func (c *Client) Close() { c.http.CloseIdleConnections() }

func (c *Client) endpoint(template string, params map[string]string) (string, error) {
	// 只对 Session 明确提供且安全的 HTTPS 端点发送凭据；本地测试禁止跨端口转发。
	clearURL := template
	for k, v := range params {
		clearURL = strings.ReplaceAll(clearURL, "{"+k+"}", strings.ReplaceAll(url.QueryEscape(v), "+", "%20"))
	}
	u, err := parseEndpoint(clearURL)
	if err != nil || strings.ContainsAny(clearURL, "{}") ||
		(!sameOrigin(c.origin, u) && (c.origin.Scheme != "https" || u.Scheme != "https")) {
		return "", apperr.New(apperr.CodeConnFailed, "JMAP Session 声明了无效或不安全的服务端点")
	}
	return clearURL, nil
}

func invoke(name, id string, args any) Invocation {
	// 所有方法参数来自本包定义的 JSON 基本类型，不传入任意应用对象。
	raw, _ := json.Marshal(args)
	return Invocation{Name: name, ID: id, Args: raw}
}

func (c *Client) Call(ctx context.Context, req Request) (Response, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	var response Response
	endpoint, err := c.endpoint(c.Session.APIURL, nil)
	if err != nil {
		return response, err
	}
	raw, err := json.Marshal(req)
	if err != nil || len(raw) > maxRPCBytes {
		return response, apperr.New(apperr.CodeInvalidInput, "JMAP 请求参数无效或过大")
	}
	res, err := request(ctx, c.http, http.MethodPost, endpoint, "application/json", "application/json", &c.config, bytes.NewReader(raw))
	if err != nil {
		return response, err
	}
	defer res.Body.Close()
	if err := decodeJSON(res, maxRPCBytes, &response); err != nil {
		return response, err
	}
	if len(response.MethodResponses) < len(req.MethodCalls) {
		return response, errInvalidResponse
	}
	return response, nil
}

func readMethod(res Response, method, id string, dst any) error {
	for _, r := range res.MethodResponses {
		if r.ID != id {
			continue
		}
		if r.Name == "error" {
			var value struct{ Type string }
			if err := json.Unmarshal(r.Args, &value); err != nil {
				return errInvalidResponse
			}
			return methodError(value.Type)
		}
		if r.Name == method {
			if err := json.Unmarshal(r.Args, dst); err != nil {
				return errInvalidResponse
			}
			return nil
		}
	}
	return errInvalidResponse
}

func methodError(kind string) error {
	switch kind {
	case "cannotCalculateChanges":
		return apperr.New(apperr.CodeJMAPStateExpired, "JMAP 增量游标已失效，需要重新对齐邮件")
	case "accountReadOnly", "forbidden":
		return apperr.New(apperr.CodeInvalidInput, "JMAP 账户或对象不允许此操作")
	case "tooLarge", "requestTooLarge", "tooManyObjects":
		return apperr.New(apperr.CodeInvalidInput, "JMAP 请求超过服务器限制")
	case "unknownMethod", "unknownCapability", "accountNotSupportedByMethod":
		return apperr.New(apperr.CodeJMAPCapabilityMissing, "服务器不支持此 JMAP 方法")
	case "stateMismatch":
		return errStateMismatch
	default:
		return apperr.New(apperr.CodeConnFailed, "JMAP 方法执行失败")
	}
}

var errStateMismatch = errors.New("JMAP 状态已变化，请重试")
