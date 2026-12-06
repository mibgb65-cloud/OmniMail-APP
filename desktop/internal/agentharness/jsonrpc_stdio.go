package agentharness

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
)

type rpcEnvelope struct {
	JSONRPC string          `json:"jsonrpc,omitempty"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

type stdioRPC struct {
	writeMu sync.Mutex
	enc     *json.Encoder
	scanner *bufio.Scanner
	nextID  int
}

func newStdioRPC(in io.Writer, out io.Reader) *stdioRPC {
	sc := bufio.NewScanner(io.LimitReader(out, 64<<20))
	sc.Buffer(make([]byte, 64<<10), 8<<20)
	return &stdioRPC{enc: json.NewEncoder(in), scanner: sc}
}

func (c *stdioRPC) sendRaw(payload any) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.enc.Encode(payload)
}

func (c *stdioRPC) notify(method string, params any, withJSONRPC bool) error {
	msg := map[string]any{"method": method}
	if params != nil {
		msg["params"] = params
	}
	if withJSONRPC {
		msg["jsonrpc"] = "2.0"
	}
	return c.sendRaw(msg)
}

func (c *stdioRPC) respondResult(id json.RawMessage, result any) error {
	return c.sendRaw(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	})
}

func (c *stdioRPC) respondError(id json.RawMessage, code int, message string) error {
	return c.sendRaw(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   map[string]any{"code": code, "message": message},
	})
}

func (c *stdioRPC) readMessage() (rpcEnvelope, error) {
	for c.scanner.Scan() {
		line := c.scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var env rpcEnvelope
		if err := json.Unmarshal(line, &env); err != nil {
			return env, ErrProtocolFailed
		}
		return env, nil
	}
	if err := c.scanner.Err(); err != nil {
		return rpcEnvelope{}, err
	}
	return rpcEnvelope{}, io.EOF
}

func (c *stdioRPC) call(method string, params any, withJSONRPC bool, result any, onEvent func(rpcEnvelope) error) error {
	c.writeMu.Lock()
	c.nextID++
	reqID := c.nextID
	req := map[string]any{"id": reqID, "method": method}
	if params != nil {
		req["params"] = params
	}
	if withJSONRPC {
		req["jsonrpc"] = "2.0"
	}
	err := c.enc.Encode(req)
	c.writeMu.Unlock()
	if err != nil {
		return ErrProtocolFailed
	}

	for {
		msg, rErr := c.readMessage()
		if rErr != nil {
			return rErr
		}
		if len(msg.ID) == 0 || msg.Method != "" {
			if onEvent != nil {
				if hErr := onEvent(msg); hErr != nil {
					return hErr
				}
			}
			continue
		}
		var gotID int
		if json.Unmarshal(msg.ID, &gotID) != nil || gotID != reqID {
			continue
		}
		if len(msg.Error) > 0 && string(msg.Error) != "null" {
			var rpcErr struct {
				Message string `json:"message"`
			}
			if json.Unmarshal(msg.Error, &rpcErr) == nil && strings.TrimSpace(rpcErr.Message) != "" {
				return errors.New(strings.TrimSpace(rpcErr.Message))
			}
			return ErrProtocolFailed
		}
		if result != nil && len(msg.Result) > 0 && string(msg.Result) != "null" {
			if json.Unmarshal(msg.Result, result) != nil {
				return ErrProtocolFailed
			}
		}
		return nil
	}
}
