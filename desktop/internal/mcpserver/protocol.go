package mcpserver

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

const (
	McpProtocol20250326 = "2025-03-26"
	McpProtocol20241105 = "2024-11-05"
	HeaderSessionID     = "Mcp-Session-Id"
)

type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type mcpContentBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

type mcpToolCallResult struct {
	Content []mcpContentBlock `json:"content"`
	IsError bool              `json:"isError,omitempty"`
}

func (m *Manager) buildHTTPHandler(boundPort int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		m.serveMcpEndpoint(w, r, boundPort)
	})
	mux.HandleFunc(apiPrefix+"/", func(w http.ResponseWriter, r *http.Request) {
		m.serveLocalAPI(w, r, boundPort)
	})
	return mux
}

func (m *Manager) serveMcpEndpoint(w http.ResponseWriter, r *http.Request, boundPort int) {
	gctx, ok := m.authorizeHTTPRequest(w, r, boundPort, TransportMCP)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Allow", "POST, DELETE")
		writeHTTPError(w, http.StatusMethodNotAllowed, "ERR_METHOD_NOT_ALLOWED", "请使用 POST /mcp")
	case http.MethodDelete:
		if sid := strings.TrimSpace(r.Header.Get(HeaderSessionID)); sid != "" {
			m.sessions.Delete(sid)
		}
		w.WriteHeader(http.StatusNoContent)
	case http.MethodPost:
		m.handleJSONRPCPost(w, r, gctx)
	default:
		w.Header().Set("Allow", "POST, DELETE")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (m *Manager) handleJSONRPCPost(w http.ResponseWriter, r *http.Request, gctx *GuardContext) {
	cleanup := gctx.bindRequest(r.Context())
	defer cleanup()
	raw, err := io.ReadAll(r.Body)
	if err != nil || strings.TrimSpace(string(raw)) == "" {
		writeJSONRPCError(w, http.StatusBadRequest, -32700, "读取请求体失败或请求体为空")
		return
	}
	if strings.HasPrefix(strings.TrimSpace(string(raw)), "[") {
		var batch []jsonRPCRequest
		if err := json.Unmarshal(raw, &batch); err != nil || len(batch) == 0 {
			writeJSONRPCError(w, http.StatusBadRequest, -32700, "解析批量 JSON-RPC 请求失败")
			return
		}
		var out []jsonRPCResponse
		for _, req := range batch {
			if resp, hasReply := m.dispatchRPC(w, gctx, req); hasReply {
				out = append(out, resp)
			}
		}
		if len(out) == 0 {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(out)
		return
	}
	var req jsonRPCRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONRPCError(w, http.StatusBadRequest, -32700, "无效的 JSON-RPC 请求格式")
		return
	}
	resp, hasReply := m.dispatchRPC(w, gctx, req)
	if !hasReply {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	writeJSONRPC(w, http.StatusOK, resp)
}

func (m *Manager) dispatchRPC(w http.ResponseWriter, gctx *GuardContext, req jsonRPCRequest) (jsonRPCResponse, bool) {
	isNote := len(req.ID) == 0 || string(req.ID) == "null"
	if strings.HasPrefix(req.Method, "notifications/") {
		return jsonRPCResponse{}, false
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		return jsonRPCResponse{JSONRPC: "2.0", ID: fallbackID(req.ID), Error: &jsonRPCError{Code: -32600, Message: "无效的 JSON-RPC 2.0 请求"}}, true
	}
	if isNote {
		return jsonRPCResponse{}, false
	}
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string                         `json:"protocolVersion"`
			ClientInfo      struct{ Name, Version string } `json:"clientInfo"`
		}
		_ = json.Unmarshal(req.Params, &p)
		ver := McpProtocol20250326
		if p.ProtocolVersion == McpProtocol20241105 {
			ver = McpProtocol20241105
		}
		peer := SanitizeClientPeerName(p.ClientInfo.Name)
		sid := newSessionID()
		m.rememberPeer(sid, gctx.Client.ID, peer)
		if peer != "" && gctx.InternalLease == nil {
			UpdateClientDetectedPeer(gctx.Session.DB, gctx.Client.ID, peer)
			gctx.Client.DetectedClient = peer
			gctx.EffectiveClientName = ResolveEffectiveClientName(gctx.Client, peer)
		}
		m.recordAudit(gctx, "initialize", buildInitAuditSummary(ver, peer, p.ClientInfo.Version), AuditAllowed, "", "", "")
		m.emitStatusChanged()
		w.Header().Set(HeaderSessionID, sid)
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"protocolVersion": ver,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "omnimail-local-mcp", "version": "1.0.0"},
			"instructions":    buildServerInstructions(gctx.Client, m.visibleTools(gctx.Client)),
		}}, true
	case "ping":
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}, true
	case "tools/list":
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": m.visibleTools(gctx.Client)}}, true
	case "tools/call":
		var p mcpToolCallParams
		if err := json.Unmarshal(req.Params, &p); err != nil || strings.TrimSpace(p.Name) == "" {
			return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Error: &jsonRPCError{Code: -32602, Message: "缺少有效的 tool 名称"}}, true
		}
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: m.executeToolCall(gctx, p.Name, p.Arguments)}, true
	default:
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Error: &jsonRPCError{Code: -32601, Message: "不支持的方法：" + req.Method}}, true
	}
}

func writeJSONRPC(w http.ResponseWriter, status int, resp jsonRPCResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func writeJSONRPCError(w http.ResponseWriter, status, code int, msg string) {
	writeJSONRPC(w, status, jsonRPCResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &jsonRPCError{Code: code, Message: msg}})
}

func fallbackID(id json.RawMessage) json.RawMessage {
	if len(id) == 0 {
		return json.RawMessage("null")
	}
	return id
}
