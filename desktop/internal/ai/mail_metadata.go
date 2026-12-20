package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"
	"unicode"

	"omnimail/internal/config"
	"omnimail/internal/mailproto"
)

// 只保留本封邮件中可由用户逐项选中的字段。原始邮件头不进入模型上下文。
type mailMetadata struct {
	sender         mailproto.EmailAddress
	toJSON, ccJSON string
	sentAt         int64
	priority       string
}

func priorityLabel(raw string) string {
	for _, key := range []string{"Importance", "X-Priority", "Priority"} {
		values := mailproto.ExtractRawHeaderValues(raw, key)
		if len(values) == 0 {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(values[0]))
		if key == "X-Priority" {
			value, _, _ = strings.Cut(value, " ")
		}
		switch value {
		case "high", "urgent", "1", "2":
			return "高"
		case "normal", "3":
			return "普通"
		case "low", "non-urgent", "4", "5":
			return "低"
		}
	}
	return ""
}

func (mail guardedMail) sharedHeaders(ctx context.Context, db *sql.DB, s config.AppSettings) ([]string, error) {
	var lines []string
	if s.AiIncludeSenderAndAttachments {
		lines = append(lines, "邮件主题: "+truncateRunes(mail.subject, 1000))
	}
	if s.AiIncludeSenderName || s.AiIncludeRecipientNames || s.AiIncludeCcNames {
		names, err := mail.participantNames(ctx, db, s)
		if err != nil {
			return nil, err
		}
		lines = append(lines, names...)
	}
	if s.AiIncludeSentAt && mail.sentAt > 0 {
		sent := time.UnixMilli(mail.sentAt)
		if sent.Year() <= 9999 {
			lines = append(lines, "发送时间: "+sent.Format(time.RFC3339))
		}
	}
	if s.AiIncludePriority && mail.priority != "" {
		lines = append(lines, "邮件优先级: "+mail.priority)
	}
	return lines, nil
}

func mailRecipients(raw string) []mailproto.EmailAddress {
	var entries []mailproto.EmailAddress
	if len(raw) > 1<<20 || json.Unmarshal([]byte(raw), &entries) != nil {
		return nil
	}
	return entries[:min(len(entries), 50)]
}

// 联系人提取和 MIME 解析可能用邮箱前缀代替缺失的显示名。
func sharedName(name, email string) string {
	name = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return ' '
		}
		return r
	}, name)), " ")
	local, _, _ := strings.Cut(email, "@")
	if name == "" || strings.ContainsAny(name, "@＠<>") || name == local || rePrivateKeyPEM.MatchString(name) {
		return ""
	}
	return truncateRunes(RedactOutgoingPrompt(name), 80)
}

func (m mailMetadata) participantNames(ctx context.Context, db *sql.DB, s config.AppSettings) ([]string, error) {
	var groups [3][]mailproto.EmailAddress
	if s.AiIncludeSenderName {
		groups[0] = []mailproto.EmailAddress{m.sender}
	}
	if s.AiIncludeRecipientNames {
		groups[1] = mailRecipients(m.toJSON)
	}
	if s.AiIncludeCcNames {
		groups[2] = mailRecipients(m.ccJSON)
	}
	var addresses []string
	for _, peers := range groups {
		for i := range peers {
			addr := strings.ToLower(strings.TrimSpace(peers[i].Email))
			peers[i].Email = addr
			if addr != "" && len(addr) <= 320 {
				addresses = append(addresses, addr)
			}
		}
	}
	names := make(map[string]string)
	if len(addresses) > 0 {
		encoded, err := json.Marshal(addresses)
		if err != nil {
			return nil, err
		}
		// 一次查出本封邮件涉及的主地址和别名。查询结果仅用于本地匹配。
		rows, err := db.QueryContext(ctx, `SELECT p.value, COALESCE(c.name, a.name), COALESCE(c.email, a.email)
    FROM json_each(?) p
    LEFT JOIN contacts c ON c.email=p.value
    LEFT JOIN contact_aliases ca ON ca.email=p.value
    LEFT JOIN contacts a ON a.id=ca.contact_id
    WHERE c.id IS NOT NULL OR a.id IS NOT NULL`, string(encoded))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var addr, name, primary string
			if err := rows.Scan(&addr, &name, &primary); err != nil {
				return nil, err
			}
			names[addr] = sharedName(name, primary)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	var lines []string
	labels := [...]string{"发件人姓名", "收件人姓名", "抄送人姓名"}
	for i, peers := range groups {
		var display []string
		for _, p := range peers {
			name := names[p.Email]
			if name == "" {
				name = sharedName(p.Name, p.Email)
			}
			if name != "" {
				display = append(display, name)
			}
		}
		if len(display) > 0 {
			lines = append(lines, labels[i]+": "+strings.Join(display, "、"))
		}
	}
	return lines, nil
}
