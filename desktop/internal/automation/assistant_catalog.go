package automation

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

const ReadHelp = "查看自动化。section=schema 获取全部事件、字段与示例，capabilities 查后台权限和服务商，models 配 query=引擎名或 omni:服务商 查可用模型与档位，runs/preview 加 taskId 查历史/预览匹配数，tasks 搜索任务，task 加 taskId 读取配置和版本。可查 rules/accounts/folders/labels/groups/contacts/clients 的名称与编号。query 按名称过滤，nextOffset 表示后续位置。"
const ChangeHelp = "按用户要求创建或编辑自动化，先用 read_automations 查看 schema 和关联对象。changes 是 JSON 对象字符串。新建时传 name 和 workflow，编辑时先读取 task，再带上 taskId、revision，只传要改的字段。数组整体替换。管理已有任务也先读 task，再单独传 changes 如 {\"operation\":\"pause\"}。由用户在对话中确认生效。"

type Inquiry struct {
	Section string `json:"section"`
	TaskID  string `json:"taskId,omitempty"`
	Query   string `json:"query,omitempty"`
	Offset  int    `json:"offset,omitempty"`
}

var directories = map[string]string{
	"tasks":    `SELECT id,name,revision,enabled,coalesce((SELECT event FROM automation_specs WHERE task_id=a.id),cadence),coalesce((SELECT archived FROM automation_execution WHERE task_id=a.id),0) FROM agent_automations a WHERE proposed_by=''`,
	"accounts": `SELECT id,name,0,1,email FROM accounts WHERE 1`,
	"rules":    `SELECT id,name,0,enabled,account_scope FROM inbox_rules WHERE 1`,
	"labels":   `SELECT id,name,0,1,'' FROM labels WHERE 1`,
	"groups":   `SELECT name AS id,name,0,1,'' FROM contact_groups WHERE 1`,
	"contacts": `SELECT id,name,0,1,email FROM contacts WHERE is_blocked=0`,
	"clients":  `SELECT id,name,0,1,'' FROM mcp_clients WHERE transport='mcp' AND revoked_at IS NULL AND 'run_automation' IN (SELECT value FROM json_each(scopes_json))`,
	"folders":  `SELECT local_folder AS id,remote_name AS name,0,1,account_id FROM remote_mailboxes WHERE local_folder<>''`,
}

func (q Inquiry) Validate() error {
	if !valid(q.TaskID, 128) || !valid(q.Query, 100) || q.Offset < 0 || q.Offset > 10000000 || oneOf(q.Section, "task", "preview", "runs") != (q.TaskID != "") {
		return invalid("请核对任务编号、检索词和分页位置")
	}
	if q.Section == "models" && q.Query != "" {
		return nil
	}
	if directories[q.Section] == "" && (!oneOf(q.Section, "task", "schema", "preview", "runs", "capabilities") || q.Query != "") {
		return invalid("请选择有效的自动化资料类别")
	}
	return nil
}

func (q Inquiry) Read(ctx context.Context, db *sql.DB) (string, error) {
	if err := q.Validate(); err != nil {
		return "", err
	}
	if q.Section == "schema" {
		return pageText(automationHelp(), q.Offset)
	}
	if q.Section == "capabilities" || q.Section == "models" {
		return "", invalid("请从已连接的助手读取模型目录")
	}
	if oneOf(q.Section, "task", "preview", "runs") {
		t, err := scanTask(db.QueryRowContext(ctx, `SELECT `+taskSelect+` FROM agent_automations WHERE id=? AND proposed_by=''`, q.TaskID))
		if err != nil {
			return "", staleEdit()
		}
		if q.Section != "task" {
			return q.inspect(ctx, db, t)
		}
		t.OriginTurn = ""
		raw, err := json.Marshal(editableTask(t))
		if err != nil {
			return "", err
		}
		return pageText(string(raw), q.Offset)
	}
	// 目录仅提供选择目标所需的字段。账号凭据、运行上下文和原信均留在本机。
	rows, err := db.QueryContext(ctx, `SELECT * FROM (`+directories[q.Section]+`) AS items
 WHERE instr(lower(name),lower(?1))>0 OR instr(lower(id),lower(?1))>0 ORDER BY name,id LIMIT 11 OFFSET ?2`, strings.TrimSpace(q.Query), q.Offset)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var out strings.Builder
	for count := 0; rows.Next(); count++ {
		var id, name, info string
		var revision int
		var enabled bool
		var archived bool
		fields := []any{&id, &name, &revision, &enabled, &info}
		if q.Section == "tasks" {
			fields = append(fields, &archived)
		}
		if err = rows.Scan(fields...); err != nil {
			return "", err
		}
		if count == 10 || out.Len() > 3100 {
			fmt.Fprintf(&out, "nextOffset=%d", q.Offset+count)
			break
		}
		item := map[string]any{"id": id, "name": name, "enabled": enabled}
		if archived {
			item["archived"] = true
		}
		if revision > 0 {
			item["revision"] = revision
		}
		if info != "" {
			item[map[string]string{"tasks": "event", "accounts": "email", "contacts": "email", "rules": "accountScope", "folders": "accountId"}[q.Section]] = info
		}
		line, _ := json.Marshal(item)
		out.Write(line)
		out.WriteByte('\n')
	}
	if err = rows.Err(); err != nil {
		return "", err
	}
	if out.Len() == 0 {
		return "没有匹配项。", nil
	}
	return out.String(), nil
}

func pageText(text string, offset int) (string, error) {
	chars := []rune(text)
	if offset >= len(chars) {
		return "", invalid("分页位置已过期，请从头读取")
	}
	const pageSize = 3800
	if offset+pageSize >= len(chars) {
		return string(chars[offset:]), nil
	}
	return string(chars[offset:offset+pageSize]) + fmt.Sprintf("\nnextOffset=%d", offset+pageSize), nil
}

func automationHelp() string {
	events := make([]string, 0, len(eventTypes))
	for id, e := range eventTypes {
		events = append(events, id+"="+e.label)
	}
	sort.Strings(events)
	return `示例 {"name":"每日摘要","engine":"omni","options":{"access":"read"},"prompt":"汇总未读邮件","cadence":"daily","localTime":"09:00","workflow":{"event":"schedule","actions":[{"type":"agent"}]}}
可改 name,engine(omni/codex/claude/codebuddy/agy),options:{provider,model,effort,access},prompt,cadence,localTime(HH:mm),localDate(YYYY-MM-DD),weekday(0周日),workflow。未提字段保留，数组用 [] 清空，数值用 0 清空，文本用空串清空。编辑后保留启停状态，禁止传 enabled、id 和 revision 到 changes。
workflow 的 event 选择事件，target 用规则/标签/文件夹/来源任务/客户端编号或分组名。内置文件夹 inbox/archive/sent/snoozed。similar_file 的 target 选 name 或 type。accounts 为邮箱编号数组。mode=AND/OR，conditions 和 exclude 为条件数组，子组为 {mode,children,negate}。值统一字符串，布尔 true/false。operator 可选 equals/not_equals/contains/not_contains/contains_any/in/not_in/starts_with/ends_with/regex/gt/gte/lt/lte。多值逗号分隔。清空视图用 view:null。
邮件字段 account sender_email sender_domain sender contact company contact_group vip recipient to cc bcc recipient_group participant_count direct cc_only subject body language reply forward invitation has_attachment attachment_name attachment_ext attachment_count attachment_size kind automated folder label rule unread starred answered waiting snoozed smart_filed first_contact keyword thread_count age_hours size date_ms direction suspicious security conflict organizer attendee rsvp。草稿与发送检查可用收件人、抄送、密送、主题正文、附件、draft_mode。日程 title organizer attendee rsvp participant_count completed。联系人 sender_email sender_domain sender contact company contact_group vip。时间 weekday hour when(business/off_hours/weekend)。资料库 attachment_name attachment_ext changed_value(created/changed/deleted)。
等待/提前/时段用 minutes。await_me/await_reply/still_unread 可改用 workdays。threshold/thread_burst/repeated_sender/sync_error 还需 count。delay 延迟分钟，batch 合并分钟，skipAutomatic 和 oncePerMail 是布尔。schedule 的顶层 cadence=once/daily/weekdays/weekly/monthly/interval，配 localTime，once 加 localDate，weekly 加 weekday，monthly 加 workflow.monthDay(1-31/-1月末/-2最后工作日)，interval 用 workflow.interval 分钟。按计划筛邮件设 workflow.filterMail=true。Omni AI 逐封判断用 semantic。
actions 为 1 至 12 个 {type,target?,days?}。agent 只能第一步且要顶层 prompt。notify 可选 target 文案，todo 要 target 标题可带 days。邮件可 read/unread/star/unstar/archive/move/add_label/remove_label/remind，移动和标签要 target，提醒需 days。before_send 仅一个 warn/confirm/block，target 为提示。
provider 仅 omni；model 空为默认，effort 查 models。access=read 自动读取全工作空间、write 另允许写入。发信和命令需逐次确认。
管理已有任务仅传 operation:pause/resume/archive/restore/run(定时)/trial(只读)，retry(重跑)/cancel(取消排队) 加 runId。任务不明先询问。
事件 ` + strings.Join(events, "，")
}
