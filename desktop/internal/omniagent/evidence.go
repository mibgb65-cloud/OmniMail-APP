package omniagent

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"omnimail/internal/agentharness"
)

// 日历只保存为本次请求计算的时段。来源和查询范围留在本机。
type calendarCheck struct {
	Source Source
	Query  arguments
	Result availability
}

func (r *Run) addCalendarEvidence(src Source, a arguments, result availability) string {
	ref := fmt.Sprintf("C%d", len(r.Calendars)+1)
	r.Calendars = append(r.Calendars, calendarCheck{src, a, result})
	state := "可用"
	if result.Conflict {
		state = "有安排"
	}
	label := fmt.Sprintf("%s · %s — %s\n%s %s · %d 分钟", result.Coverage, a.Start, a.End, a.Requested, state, a.Minutes)
	if len(result.Slots) > 0 {
		label += "\n可选时间 · " + strings.Join(result.Slots, "、")
	}
	r.Progress.Sources = append(r.Progress.Sources, agentharness.OmniSource{Kind: "availability", Ref: ref, Label: label, Read: true, AccountID: src.Account})
	data, _ := json.Marshal(struct {
		Ref       string `json:"ref"`
		Requested string `json:"requested"`
		Minutes   int    `json:"minutes"`
		availability
	}{ref, a.Requested, a.Minutes, result})
	return string(data)
}

func checkCalendars(ctx context.Context, db sourceDB, r *Run) error {
	for _, check := range r.Calendars {
		actual, err := freeSlots(ctx, db, check.Source, check.Query)
		if err != nil || digest(actual) != digest(check.Result) {
			return ErrScope
		}
	}
	return ctx.Err()
}

func (r *Run) markRead(ref string) {
	for i, s := range r.Progress.Sources {
		if s.Ref == ref {
			r.Progress.Sources[i].Read = true
			return
		}
	}
}

func (r *Run) readRef(ref string) bool {
	for _, s := range r.Progress.Sources {
		if s.Ref == ref && s.Read {
			return true
		}
	}
	return false
}

var sourceMention = regexp.MustCompile(`(?i)[\[【]\s*([msc][0-9]+)\s*[\]】]`)
var clockMention = regexp.MustCompile(`(?:^|[^0-9:+-])([01]?[0-9]|2[0-3])[:：]([0-5][0-9])`)
var claimedWrite = regexp.MustCompile(`(?i)(?:我(?:已经?|帮你)?发好了|已(?:经)?成功(?:发送|投递|保存|创建)|(?:邮件|回复)发出去了|(?:已经?|成功|完成了)(?:为你|帮你|替你|经|将邮件|把邮件|向对方|将回复|将草稿|把草稿| )*(?:发出|发送|投递|保存|存入|加入发件箱|提交审批|添加(?:到)?日程|创建(?:了)?(?:会议|日程|任务))|(?:\b(?:i(?:'ve| have)?|we(?:'ve| have)?|was|has been|successfully)\s+(?:sent|saved|scheduled|queued|created)\b)|(?:\b(?:mail|message|reply|draft) (?:sent|saved|queued)\b))`)

func (r *Run) validReferences(text string) bool {
	for _, match := range sourceMention.FindAllStringSubmatch(text, -1) {
		if !r.readRef(strings.ToUpper(match[1])) {
			return false
		}
	}
	return true
}

// 自由文本中明确出现的时刻必须有本次忙闲计算支撑。结构化日程再比较完整时间和时长。
func (r *Run) validTimes(text, account string, includeRequest bool) bool {
	if len(r.Calendars) == 0 {
		return true
	}
	clocks := map[string]bool{}
	for _, check := range r.Calendars {
		if account != "" && check.Source.Account != account {
			continue
		}
		times := append([]string(nil), check.Result.Slots...)
		if includeRequest || !check.Result.Conflict {
			times = append(times, check.Query.Requested)
		}
		for _, value := range times {
			at, err := time.Parse(time.RFC3339, value)
			if err != nil {
				return false
			}
			clocks[at.Format("15:04")] = true
			if includeRequest {
				clocks[at.Add(time.Duration(check.Query.Minutes)*time.Minute).Format("15:04")] = true
			}
		}
	}
	for _, m := range clockMention.FindAllStringSubmatch(text, -1) {
		hour := m[1]
		if len(hour) == 1 {
			hour = "0" + hour
		}
		if !clocks[hour+":"+m[2]] {
			return false
		}
	}
	return true
}

func (r *Run) validSlot(account string, a arguments) bool {
	if len(r.Calendars) == 0 {
		return true
	}
	start, end, err := a.window()
	if err != nil {
		return false
	}
	for _, check := range r.Calendars {
		if check.Source.Account != account || end.Sub(start) != time.Duration(check.Query.Minutes)*time.Minute {
			continue
		}
		times := append([]string(nil), check.Result.Slots...)
		if !check.Result.Conflict {
			times = append(times, check.Query.Requested)
		}
		for _, slot := range times {
			if at, e := time.Parse(time.RFC3339, slot); e == nil && at.Equal(start) {
				return true
			}
		}
	}
	return false
}

func (r *Run) conclusion(text string) string {
	if r.PendingWrite != "" {
		return text
	}
	if r.requiresWriteReceipt() || r.claimsWrite(text) {
		if receipts := r.writeSummary(); receipts != "" {
			return receipts
		}
		return r.unverifiedAnswer()
	}
	if !r.validReferences(text) || !r.validTimes(text, "", true) {
		// 已确认定位的操作可据回执报告，正文引用仍需本轮实际读取。
		if r.OpenedRef != "" && !r.readRef(r.OpenedRef) {
			return r.writeSummary()
		}
		r.Progress.Partial = true
		return r.withReceipts("部分引用或时间无法核实，请展开资料查看本次已核对的内容。")
	}
	return strings.TrimSpace(text)
}
