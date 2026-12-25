package mcpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"omnimail/internal/apperr"
)

const (
	apiPrefix   = "/api/v1"
	apiAccounts = apiPrefix + "/accounts"
	apiMessages = apiPrefix + "/messages"
	apiThreads  = apiPrefix + "/threads/"
)

func localAPIEndpoint(tool string) string {
	switch tool {
	case "list_accounts":
		return http.MethodGet + " " + apiAccounts
	case "search_messages":
		return http.MethodGet + " " + apiMessages
	case "get_thread":
		return http.MethodGet + " " + apiThreads + "{id}"
	default:
		return ""
	}
}

func (m *Manager) serveLocalAPI(w http.ResponseWriter, r *http.Request, port int) {
	gctx, ok := m.authorizeHTTPRequest(w, r, port, TransportAPI)
	if !ok {
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeHTTPError(w, http.StatusMethodNotAllowed, "ERR_METHOD_NOT_ALLOWED", "只支持 GET")
		return
	}
	if r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
		writeAPIError(w, apperr.New(apperr.CodeInvalidInput, "GET 请求不能包含请求体"))
		return
	}
	tool, args, err := localAPICall(r.URL.Path, r.URL.RawQuery)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	data, err := m.invokeTool(gctx, tool, args)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	// 搜索期间可能锁屏或切换空间，不向已失效的会话写回结果。
	active, _, locked := m.profMgr.InspectActiveState()
	if locked || active != gctx.Session {
		writeHTTPError(w, http.StatusForbidden, apperr.CodeMcpForbidden, "当前工作空间已锁定或切换")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(data)
}

func localAPICall(path, rawQuery string) (string, json.RawMessage, error) {
	invalid := apperr.New(apperr.CodeInvalidInput, "无效的查询参数")
	if len(rawQuery) > 4096 || len(path) > 256 {
		return "", nil, invalid
	}
	switch {
	case path == apiAccounts && rawQuery == "":
		return "list_accounts", nil, nil
	case path == apiAccounts:
		return "", nil, invalid
	case path == apiMessages:
		args, err := localAPISearchArgs(rawQuery)
		return "search_messages", args, err
	case strings.HasPrefix(path, apiThreads):
		id := strings.TrimPrefix(path, apiThreads)
		if rawQuery != "" || id == "" || id != strings.TrimSpace(id) ||
			strings.ContainsAny(id, `/\`) || !validInputText(id, 128) {
			return "", nil, invalid
		}
		args, _ := json.Marshal(map[string]string{"id": id})
		return "get_thread", args, nil
	default:
		return "", nil, apperr.New(apperr.CodeNotFound, "未找到 API 路径")
	}
}

func localAPISearchArgs(rawQuery string) (json.RawMessage, error) {
	invalid := apperr.New(apperr.CodeInvalidInput, "无效的邮件检索参数")
	params, err := url.ParseQuery(rawQuery)
	if err != nil {
		return nil, invalid
	}
	args := map[string]any{"limit": 25}
	for key, vals := range params {
		if len(vals) != 1 {
			return nil, invalid
		}
		s := vals[0]
		switch key {
		case "query":
			if !validInputText(s, 1024) {
				return nil, invalid
			}
		case "accountId":
			if s == "" || s != strings.TrimSpace(s) || !validInputText(s, 128) {
				return nil, invalid
			}
		case "folder":
			if !validInputText(s, 64) {
				return nil, invalid
			}
		case "cursor":
			ts, id, ok := strings.Cut(s, ":")
			if _, err := strconv.ParseInt(ts, 10, 64); !ok || err != nil ||
				id == "" || !validInputText(s, 256) {
				return nil, invalid
			}
		case "limit":
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 50 {
				return nil, invalid
			}
			args[key] = n
			continue
		default:
			return nil, invalid
		}
		args[key] = s
	}
	return json.Marshal(args)
}

func writeAPIError(w http.ResponseWriter, err error) {
	var typed *apperr.AppError
	if errors.As(err, &typed) {
		switch code := apperr.CodeOf(err); code {
		case apperr.CodeInvalidInput:
			writeHTTPError(w, http.StatusBadRequest, code, typed.Message)
			return
		case apperr.CodeMcpForbidden, apperr.CodeMcpSensitiveBlocked:
			writeHTTPError(w, http.StatusForbidden, code, typed.Message)
			return
		case apperr.CodeNotFound:
			writeHTTPError(w, http.StatusNotFound, code, typed.Message)
			return
		}
	}
	writeHTTPError(w, http.StatusInternalServerError, apperr.CodeInternal, "本地邮件查询失败")
}
