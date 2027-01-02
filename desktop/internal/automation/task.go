package automation

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

// Task 保存在单个工作空间内。日历日期和时刻按本机时区解释。
type Task struct {
	Options      *Options    `json:"options,omitempty"`
	Archived     bool        `json:"archived,omitempty"`
	OriginTurn   string      `json:"originTurn,omitempty"`
	Operation    string      `json:"operation,omitempty"`
	RunID        int64       `json:"runId,omitempty"`
	Edit         *EditTarget `json:"edit,omitempty"`
	Workflow     *Workflow   `json:"workflow,omitempty"`
	Engine       string      `json:"engine,omitempty"`
	ModelTarget  string      `json:"-"`
	ScopeVersion uint64      `json:"-"`
	ProposedBy   string      `json:"proposedBy"`
	ID           string      `json:"id"`
	Revision     int         `json:"revision"`
	Name         string      `json:"name"`
	Prompt       string      `json:"prompt"`
	Enabled      bool        `json:"enabled"`
	Cadence      string      `json:"cadence"`
	LocalTime    string      `json:"localTime"`
	LocalDate    string      `json:"localDate"`
	Weekday      int         `json:"weekday"`
	AccountID    string      `json:"accountId"`
	Sender       string      `json:"sender"`
	Subject      string      `json:"subject"`
	NextAt       int64       `json:"nextAt"`
}

func invalid(msg string) error { return apperr.New(apperr.CodeInvalidInput, msg) }

func valid(s string, max int) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= max
}

func (t Task) UsesAgent() bool { return t.Workflow == nil || t.Workflow.has("agent") }

func (t *Task) normalize(now time.Time) error {
	if err := t.validateExecution(); err != nil {
		return err
	}
	if t.Engine == "omni" && t.Enabled && t.UsesAgent() && t.ModelTarget == "" {
		return invalid("请先设置 Omni AI 模型")
	}
	t.Name = strings.TrimSpace(t.Name)
	t.Prompt = strings.TrimSpace(t.Prompt)
	t.NextAt = 0
	if !valid(t.Name, 80) || t.Name == "" || strings.ContainsAny(t.Name, "\n\r") || !valid(t.Prompt, 12000) || (t.Prompt == "" && t.Workflow == nil) {
		return invalid("请填写任务名称（最多 80 字）和指令（最多 12000 字）")
	}
	if !valid(t.ID, 128) || t.Revision < 0 || (t.ID == "") != (t.Revision == 0) {
		return invalid("任务版本无效")
	}
	if t.Workflow != nil {
		if err := t.validateWorkflow(); err != nil {
			return err
		}
		if t.Cadence == "event" {
			return nil
		}
	}
	if t.Cadence == "mail" {
		t.LocalDate, t.LocalTime, t.Weekday = "", "", 0
		t.Sender = strings.ToLower(strings.TrimSpace(t.Sender))
		t.Subject = strings.TrimSpace(t.Subject)
		if !valid(t.Sender, 320) || !valid(t.AccountID, 128) || !valid(t.Subject, 200) {
			return invalid("邮件条件过长或含无效字符")
		}
		addr, err := mail.ParseAddress(t.Sender)
		if err != nil || addr.Address != t.Sender {
			return invalid("请填写单个完整的发件人邮箱地址")
		}
		return nil
	}
	t.AccountID, t.Sender, t.Subject = "", "", ""
	if t.Cadence != "weekly" {
		t.Weekday = 0
	}
	if t.Cadence != "once" {
		t.LocalDate = ""
	}
	when, err := t.next(now)
	if err != nil {
		return err
	}
	if t.Enabled {
		if when.IsZero() {
			return invalid("请选择将来的运行时间")
		}
		t.NextAt = when.UnixMilli()
	}
	return nil
}

func (t Task) next(after time.Time) (time.Time, error) {
	var zero time.Time
	if t.Workflow != nil && t.Cadence == "interval" {
		if t.Workflow.Interval < 1 || t.Workflow.Interval > 525600 {
			return zero, invalid("请填写有效的间隔分钟数")
		}
		return after.Add(time.Duration(t.Workflow.Interval) * time.Minute), nil
	}
	clock, err := time.Parse("15:04", t.LocalTime)
	if err != nil || clock.Format("15:04") != t.LocalTime {
		return zero, invalid("请输入有效时间 HH:mm")
	}
	if t.Workflow != nil && t.Cadence == "monthly" {
		return nextMonth(after, clock, t.Workflow.MonthDay)
	}
	if t.Cadence == "once" {
		value := t.LocalDate + " " + t.LocalTime
		const format = "2006-01-02 15:04"
		due, err := time.ParseInLocation(format, value, after.Location())
		if err != nil || due.Format(format) != value {
			return zero, invalid("请选择有效的日期和时间")
		}
		if !due.After(after) {
			return zero, nil
		}
		return due, nil
	}
	if t.Cadence != "daily" && t.Cadence != "weekdays" && t.Cadence != "weekly" || t.Weekday < 0 || t.Weekday > 6 {
		return zero, invalid("请选择运行频率和星期")
	}
	// 按日历递增，跳过夏令时切换导致本地时刻不存在的那天。
	for offset := 0; offset <= 14; offset++ {
		day := after.AddDate(0, 0, offset)
		weekday := day.Weekday()
		if t.Cadence == "weekdays" && (weekday == time.Saturday || weekday == time.Sunday) {
			continue
		}
		if t.Cadence == "weekly" && int(weekday) != t.Weekday {
			continue
		}
		due := time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), 0, 0, day.Location())
		if due.After(after) && due.Format("15:04") == t.LocalTime {
			return due, nil
		}
	}
	return zero, invalid("无法计算下次运行时间")
}
