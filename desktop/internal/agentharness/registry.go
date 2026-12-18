package agentharness

import (
	"os"
	"path/filepath"
	"strings"

	"omnimail/internal/config"
	"omnimail/internal/documentread"
)

type SkillMetaDTO struct {
	Disabled    bool   `json:"disabled,omitempty"`
	ID          string `json:"id"`
	Slash       string `json:"slash"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
	Custom      bool   `json:"custom,omitempty"`
}

type KnowledgeScanDTO struct {
	Dir      string         `json:"dir"`
	Name     string         `json:"name"`
	DocCount int            `json:"docCount"`
	MdCount  int            `json:"mdCount"`
	PdfCount int            `json:"pdfCount"`
	TxtCount int            `json:"txtCount"`
	CsvCount int            `json:"csvCount"`
	Skills   []SkillMetaDTO `json:"skills"`
}

func BuiltinSkills() []SkillMetaDTO {
	return []SkillMetaDTO{
		{
			ID:          "triage",
			Slash:       "/triage",
			Title:       "今日未读智能分拣",
			Description: "聚合紧急客户邮件与待办，在收件箱高亮并生成行动清单",
			Prompt:      "请调用 search_messages 检索最新未读邮件，筛选出紧急客户来信与待办事项，调用 ui_highlight_messages 在收件箱高亮对应邮件，并输出清晰的行动清单。",
		},
		{
			ID:          "reply-with-kb",
			Slash:       "/reply-with-kb",
			Title:       "结合知识库拟稿弹窗",
			Description: "检索挂载目录报价/FAQ 事实，自动打开写信窗填入带依据的正文",
			Prompt:      "请先读取当前工作区选中邮件（get_workspace_context / get_thread），结合当前只读知识库目录内的文档核对准确事实，然后调用 ui_open_compose_prefill 打开写信窗预填回复草稿。",
		},
		{
			ID:          "schedule",
			Slash:       "/schedule",
			Title:       "查日历空闲并附会议邀请",
			Description: "联动本地日历检测空闲时段，自动预填内联 METHOD:REQUEST 邀请卡",
			Prompt:      "请调用 list_calendar_events 检查目标日期的本地日程与冲突情况，挑选空闲时段，并通过 ui_open_compose_prefill 预填附带 calendarInvite 会议邀请卡的邮件草稿。",
		},
		{
			ID:          "batch-draft",
			Slash:       "/batch-draft",
			Title:       "客户跟进批量草稿队列",
			Description: "按筛选结果批量生成定制化草稿入草稿箱，逐封可视化审阅发送",
			Prompt:      "请根据筛选条件检索目标客户邮件与联系人（search_messages / search_contacts），逐封调用 create_draft 生成定制化跟进草稿并汇总草稿清单供人工审阅。",
		},
	}
}

func ScanKnowledgeDirectory(rawDir string) (KnowledgeScanDTO, error) {
	skills := BuiltinSkills()
	if strings.TrimSpace(rawDir) == "" {
		return KnowledgeScanDTO{Skills: skills}, nil
	}
	validDir, err := config.ValidateAgentKnowledgeDir(rawDir)
	if err != nil {
		return KnowledgeScanDTO{Skills: skills}, err
	}
	res := KnowledgeScanDTO{
		Dir:    validDir,
		Name:   filepath.Base(validDir),
		Skills: skills,
	}
	const maxVisited = 2000
	visited := 0
	_ = filepath.WalkDir(validDir, func(path string, d os.DirEntry, wErr error) error {
		if wErr != nil {
			return nil
		}
		visited++
		if visited > maxVisited {
			return filepath.SkipAll
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(d.Name())) {
		case ".md":
			res.MdCount++
			res.DocCount++
		case ".pdf":
			res.PdfCount++
			res.DocCount++
		case ".txt":
			res.TxtCount++
			res.DocCount++
		case ".csv":
			res.CsvCount++
			res.DocCount++
		default:
			if documentread.Supported(d.Name()) {
				res.DocCount++
			}
		}
		return nil
	})

	skillsDir := filepath.Join(validDir, ".omnimail", "skills")
	if entries, sErr := os.ReadDir(skillsDir); sErr == nil {
		for _, ent := range entries {
			if ent.IsDir() || !strings.EqualFold(filepath.Ext(ent.Name()), ".md") {
				continue
			}
			base := strings.TrimSuffix(ent.Name(), filepath.Ext(ent.Name()))
			id := sanitizeSkillSlug(base)
			if id == "" {
				continue
			}
			rawBytes, rErr := os.ReadFile(filepath.Join(skillsDir, ent.Name()))
			if rErr != nil || len(rawBytes) == 0 || len(rawBytes) > 32<<10 {
				continue
			}
			body := strings.TrimSpace(string(rawBytes))
			firstLine := strings.TrimSpace(strings.TrimPrefix(strings.Split(body, "\n")[0], "#"))
			if firstLine == "" {
				firstLine = id
			}
			res.Skills = append(res.Skills, SkillMetaDTO{
				ID:          id,
				Slash:       "/" + id,
				Title:       firstLine,
				Description: "自定义知识库技能 (.omnimail/skills/" + ent.Name() + ")",
				Prompt:      body,
				Custom:      true,
			})
		}
	}
	return res, nil
}

func sanitizeSkillSlug(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), "-_")
	if len(out) > 32 {
		out = out[:32]
	}
	return out
}
