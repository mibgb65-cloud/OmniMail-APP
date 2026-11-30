package jmap

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

var (
	ErrPushUnsupported = errors.New("JMAP 服务器不支持 EventSource 推送")
	ErrPushIdle        = errors.New("JMAP EventSource 心跳超时")
)

func (c *Client) openEventSource(ctx context.Context) (*http.Response, error) {
	if c.Session.EventSourceURL == "" {
		return nil, ErrPushUnsupported
	}
	endpoint, err := c.endpoint(c.Session.EventSourceURL, map[string]string{
		"types": "Email,Mailbox", "closeafter": "no", "ping": "60",
	})
	if err != nil {
		return nil, err
	}
	res, err := request(ctx, c.http, http.MethodGet, endpoint, "", "text/event-stream", &c.config, nil)
	if err != nil {
		return nil, err
	}
	switch res.StatusCode {
	case 404, 405, 501:
		err = ErrPushUnsupported
	default:
		err = statusError(res.StatusCode)
		if err == nil && !isContentType(res, "text/event-stream") {
			err = ErrPushUnsupported
		}
	}
	if err != nil {
		res.Body.Close()
		return nil, err
	}
	return res, nil
}

type PushCallbacks struct {
	Connected   func()
	Heartbeat   func()
	StateChange func(emailState, mailboxState string)
}

func (c *Client) WatchEventSource(ctx context.Context, callbacks PushCallbacks) error {
	return c.watch(ctx, 90*time.Second, callbacks)
}

func (c *Client) watch(ctx context.Context, idle time.Duration, callbacks PushCallbacks) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	res, err := c.openEventSource(ctx)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if callbacks.Connected != nil {
		callbacks.Connected()
	}
	timer := time.AfterFunc(idle, func() { cancel(ErrPushIdle) })
	defer timer.Stop()
	scan := bufio.NewScanner(res.Body)
	scan.Buffer(make([]byte, 8<<10), 256<<10)
	var event string
	var data strings.Builder
	for scan.Scan() {
		timer.Reset(idle)
		line := scan.Text()
		switch {
		case line == "":
			if err := c.dispatchEvent(event, data.String(), callbacks); err != nil {
				return err
			}
			event = ""
			data.Reset()
		case strings.HasPrefix(line, ":"):
			if callbacks.Heartbeat != nil {
				callbacks.Heartbeat()
			}
		default:
			field, value, _ := strings.Cut(line, ":")
			value = strings.TrimPrefix(value, " ")
			switch field {
			case "event":
				event = value
			case "data":
				if data.Len()+len(value)+1 > 256<<10 {
					return errInvalidResponse
				}
				data.WriteString(value)
				data.WriteByte('\n')
			}
		}
	}
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	return errors.New("JMAP EventSource 连接已中断")
}

func (c *Client) dispatchEvent(event, data string, callbacks PushCallbacks) error {
	switch event {
	case "ping":
		if callbacks.Heartbeat != nil {
			callbacks.Heartbeat()
		}
	case "state":
		var change StateChange
		if json.Unmarshal([]byte(data), &change) != nil || change.Type != "StateChange" {
			return errInvalidResponse
		}
		states := change.Changed[c.AccountID()]
		if callbacks.StateChange != nil && (states["Email"] != "" || states["Mailbox"] != "") {
			callbacks.StateChange(states["Email"], states["Mailbox"])
		}
	}
	return nil
}
