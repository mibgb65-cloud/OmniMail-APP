package automation

import (
	"omnimail/internal/conditions"
	"omnimail/internal/search"
	"slices"
	"strings"
)

type Action struct {
	Type   string `json:"type"`
	Target string `json:"target,omitempty"`
	Days   int    `json:"days,omitempty"`
}

// Workflow 是新表单的完整规则。旧任务没有此项，继续遵循原来的计划和来信条件。
type Workflow struct {
	View          *search.MailSearchQuery `json:"view,omitempty"`
	Event         string                  `json:"event"`
	Target        string                  `json:"target,omitempty"`
	Accounts      []string                `json:"accounts,omitempty"`
	Mode          string                  `json:"mode"`
	Conditions    []conditions.Condition  `json:"conditions,omitempty"`
	Exclude       []conditions.Condition  `json:"exclude,omitempty"`
	Semantic      string                  `json:"semantic,omitempty"`
	SkipAutomatic bool                    `json:"skipAutomatic,omitempty"`
	OncePerMail   bool                    `json:"oncePerMail,omitempty"`
	FilterMail    bool                    `json:"filterMail,omitempty"`
	Minutes       int                     `json:"minutes,omitempty"`
	Workdays      int                     `json:"workdays,omitempty"`
	Count         int                     `json:"count,omitempty"`
	Delay         int                     `json:"delay,omitempty"`
	Batch         int                     `json:"batch,omitempty"`
	Interval      int                     `json:"interval,omitempty"`
	MonthDay      int                     `json:"monthDay,omitempty"`
	Actions       []Action                `json:"actions"`
}

func (w *Workflow) nodes() []conditions.Condition { return slices.Concat(w.Conditions, w.Exclude) }
func (w *Workflow) has(action string) bool {
	return slices.ContainsFunc(w.Actions, func(a Action) bool { return a.Type == action })
}
func (w *Workflow) allowsAccount(account string) bool {
	return len(w.Accounts) == 0 || slices.Contains(w.Accounts, account)
}
func (w *Workflow) match(v conditions.Values) bool {
	if !w.allowsAccount(v.First("account")) || w.SkipAutomatic && v.First("automated") == "true" {
		return false
	}
	if len(w.Exclude) > 0 && conditions.Match(w.Exclude, "OR", v) {
		return false
	}
	return len(w.Conditions) == 0 || conditions.Match(w.Conditions, w.Mode, v)
}

func (w *Workflow) validateFilter() error {
	if _, ok := eventTypes[w.Event]; !ok {
		return invalid("请选择有效的触发事件")
	}
	if w.View != nil {
		if !w.messageEvent() {
			return invalid("此事件不支持邮件视图")
		}
		if _, _, err := w.viewClause(); err != nil {
			return err
		}
	}
	if w.Mode == "" {
		w.Mode = "AND"
	}
	if len(w.Accounts) > 64 || len(w.Conditions)+len(w.Exclude) > 64 || !valid(w.Target, 1024) {
		return invalid("请检查邮箱和匹配条件的数量")
	}
	for _, account := range w.Accounts {
		if !valid(account, 128) || strings.TrimSpace(account) == "" {
			return invalid("请选择可用邮箱")
		}
	}
	if w.needsTarget() && strings.TrimSpace(w.Target) == "" {
		return invalid("请选择事件关联的对象")
	}
	if w.Event == "matched" && len(w.Conditions) == 0 {
		return invalid("请先设置需要满足的条件")
	}
	if err := conditions.Validate(w.nodes(), w.Mode, false); err != nil {
		return err
	}
	if err := w.validateFields(w.nodes()); err != nil {
		return err
	}
	if w.Delay < 0 || w.Delay > 525600 || w.Batch < 0 || w.Batch > 10080 || w.Minutes < 0 || w.Minutes > 525600 || w.Workdays < 0 || w.Workdays > 365 || w.Count < 0 || w.Count > 10000 {
		return invalid("时间或数量超出范围")
	}
	if w.Workdays > 0 && !oneOf(w.Event, "await_me", "await_reply", "still_unread") {
		return invalid("此事件请使用实际时间间隔")
	}
	if oneOf(w.Event, "thread_burst", "repeated_sender") && w.Count > 64 {
		return invalid("一次会话最多汇总 64 封邮件")
	}
	return w.validateOptions()
}

func (w *Workflow) validateActions() error {
	if len(w.Actions) < 1 || len(w.Actions) > 12 {
		return invalid("请设置 1 至 12 项执行操作")
	}
	agent := false
	for i, a := range w.Actions {
		if !valid(a.Target, 512) || a.Days != 0 && !oneOf(a.Type, "todo", "remind") || a.Target != "" && !oneOf(a.Type, "confirm", "block", "warn", "notify", "todo", "add_label", "remove_label", "move") {
			return invalid("操作目标无效")
		}
		if w.Event == "before_send" {
			if len(w.Actions) != 1 || !oneOf(a.Type, "warn", "confirm", "block") || strings.TrimSpace(a.Target) == "" || w.Delay+w.Batch != 0 {
				return invalid("请选择发送前检查方式并填写提示")
			}
			continue
		}
		switch a.Type {
		case "agent":
			if agent || i != 0 {
				return invalid("智能体仅可作为首个操作，成功后再执行其余操作")
			}
			agent = true
		case "notify":
		case "todo":
			if strings.TrimSpace(a.Target) == "" || a.Days < 0 || a.Days > 365 {
				return invalid("请填写待办标题及天数")
			}
		case "read", "unread", "star", "unstar", "archive", "move", "add_label", "remove_label", "remind":
			if !w.nativeMail() {
				return invalid("此事件无法执行邮件操作")
			}
			if oneOf(a.Type, "add_label", "remove_label", "move") && strings.TrimSpace(a.Target) == "" {
				return invalid("请选择操作目标")
			}
			if a.Type == "remind" && oneOf(w.Event, "sent", "replied", "await_reply") {
				return invalid("待回复提醒只适用于来信")
			}
			if a.Type == "remind" && (a.Days < 1 || a.Days > 365) {
				return invalid("请设置 1 至 365 天后的提醒")
			}
		default:
			return invalid("请选择可用的操作")
		}
	}
	return nil
}
