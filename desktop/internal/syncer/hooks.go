package syncer

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

type IngestSource string

const (
	IngestSourceInitial     IngestSource = "initial"
	IngestSourceBackfill    IngestSource = "backfill"
	IngestSourceIncremental IngestSource = "incremental"
)

type PreIngestDecision struct {
	OverrideFolder string
	HitRuleIDs     []string
	MarkRead       bool
	MarkStarred    bool
	AddLabelIDs    []string
	SecurityJSON   string
	MeetingJSON    string
	SuppressNotify bool
}

// Original 是同步来源，Workflow 是收件规则处理后的位置，Final 还包含智能归类结果。
type IngestFolders struct {
	Original, Workflow, Final string
}

// PipelineHooks 解耦同步入库管线与通讯录提取、黑名单、规则引擎、钓鱼评分、ICS 解析和休假回复。
type PipelineHooks interface {
	BeforeMessageInsert(tx *sql.Tx, accountID, accountEmail string, parsed *mailproto.ParsedEmail, defaultFolder string, source IngestSource) PreIngestDecision
	AfterMessageCommit(db *sql.DB, accountID, accountEmail, msgID string, folders IngestFolders, parsed *mailproto.ParsedEmail, isNew, finalUnread bool, source IngestSource, suppressNotify bool)
}

// 只在增量邮件入库时排队，提交成功后才唤醒自动化。
type incomingTaskHooks interface {
	QueueIncomingTasks(tx *sql.Tx, account, id, rfcID, sender, subject, original, final string, now int64) (bool, error)
	WakeIncomingTasks(db *sql.DB)
}

func AppendSyncLog(
	db *sql.DB,
	profileDir, accountID, protocol, level, stage string,
	durMs int64,
	message, detail string,
) {
	cleanMsg := security.RedactSensitive(message)
	cleanDetail := security.RedactSensitive(detail)
	now := time.Now()

	if db != nil {
		_, _ = db.Exec(`
			INSERT INTO sync_logs(account_id, protocol, level, stage, duration_ms, message, detail, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, accountID, protocol, level, stage, durMs, cleanMsg, cleanDetail, now.UnixMilli())
		// 环状保留最近 2000 条记录
		_, _ = db.Exec(`DELETE FROM sync_logs WHERE id NOT IN (SELECT id FROM sync_logs ORDER BY id DESC LIMIT 2000)`)
	}

	if profileDir != "" {
		logsDir := filepath.Join(profileDir, "logs")
		_ = os.MkdirAll(logsDir, 0o700)
		logFile := filepath.Join(logsDir, "sync.log")
		rotateLogIfNeeded(logFile, 5*1024*1024)
		line := fmt.Sprintf("[%s] [%s] [%s/%s] acc=%s (%dms) %s %s\n",
			now.Format("2006-01-02 15:04:05"), level, protocol, stage, accountID, durMs, cleanMsg, cleanDetail)
		if f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
			_, _ = f.WriteString(line)
			_ = f.Close()
		}
	}
}

func rotateLogIfNeeded(path string, maxBytes int64) {
	st, err := os.Stat(path)
	if err != nil || st.Size() < maxBytes {
		return
	}
	_ = os.Remove(path + ".2")
	_ = os.Rename(path+".1", path+".2")
	_ = os.Rename(path, path+".1")
}
