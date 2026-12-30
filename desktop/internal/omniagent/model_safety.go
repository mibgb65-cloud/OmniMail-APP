package omniagent

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"regexp"
	"slices"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
)

func (r *Run) hasTextSources() bool {
	return slices.ContainsFunc(r.Sources, func(s Source) bool { return s.Kind == "mail" || s.Kind == "calendar" })
}

func (r *Run) hasAllowedTrace() bool {
	return slices.ContainsFunc(r.Traces, func(t agentharness.ToolTraceItem) bool { return t.Status == "allowed" })
}

var safeCallID = regexp.MustCompile(`^[a-zA-Z0-9_.:/-]{1,256}$`)

// json/v2 拒绝重复键和非法 Unicode。允许的字段和必填项来自同一份 Eino 工具声明。
func declaredFields(c ai.AgentCall) (map[string]jsontext.Value, error) {
	var fields map[string]jsontext.Value
	if jsonv2.Unmarshal(c.Args, &fields) != nil || fields == nil {
		return nil, errArguments
	}
	for _, def := range definitions {
		if def.Name != c.Name {
			continue
		}
		params, err := def.ToJSONSchema()
		if err != nil {
			return nil, errArguments
		}
		for key, value := range fields {
			if _, ok := params.Properties.Get(key); !ok || value.Kind() == jsontext.KindNull {
				return nil, errArguments
			}
		}
		for _, key := range params.Required {
			if fields[key] == nil {
				return nil, errArguments
			}
		}
		return fields, nil
	}
	return nil, ErrScope
}

func (r *Run) validateCall(c *ai.AgentCall) error {
	if !safeCallID.MatchString(c.ID) {
		return errArguments
	}
	if tool, ok := r.workspaceTools[c.Name]; ok {
		return tool.validate(c.Args)
	}
	if c.Name == "search_messages" && r.SearchAsOf == 0 {
		// 数据库按毫秒记录，半开区间应包含发起检索的这一毫秒。
		r.SearchAsOf = time.Now().UnixMilli() + 1
	}
	a, _, err := r.parse(*c)
	if err == nil && c.Name == "search_messages" {
		// 等待前固定目标和半开时间区间，用户决定后原样使用。
		c.Args, err = json.Marshal(a.fixedSearch())
	}
	return err
}

// 无效请求只保留拒绝结果，不把未声明的字段或模型提供的任意工具名放入检查点。
func (r *Run) sanitizeCalls(result *ai.AgentResponse) {
	for i := range result.Calls {
		c := &result.Calls[i]
		if err := r.validateCall(c); err != nil {
			r.noteDraftFailure(c, r.Progress.Tools+i+1)
			var args map[string]any
			_ = json.Unmarshal(c.Args, &args)
			key := digest([]any{c.Name, args})[:16]
			c.Rejection = err.Error()
			switch {
			case err == ErrScope:
				c.Rejection = "本次任务未开放该工具，请使用当前工具列表和已选资料。"
			}
			if info := r.callInfo(c.Name); info != nil {
				c.RejectedTool = info.Name
			}
			c.Name = "invalid_call"
			c.Args = json.RawMessage("{}")
			c.NativeID = ""
			c.ID = "denied-" + key + "." + digest([]any{len(r.Rounds), i})[:16]
			c.Signature = ""
			r.FreshProtocol = true
		}
	}
}
