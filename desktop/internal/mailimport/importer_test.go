package mailimport

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"

	"omnimail/internal/accounts"
	"omnimail/internal/storage"
	"omnimail/internal/syncer"
)

func openImportTestEnv(t *testing.T) (*storage.BlobStore, string, func()) {
	t.Helper()
	dir := t.TempDir()
	blobs := storage.NewBlobStore(dir)
	return blobs, dir, func() {}
}

func makeTestEML(msgID, from, to, subject, dateHdr, body string) []byte {
	var sb strings.Builder
	if msgID != "" {
		sb.WriteString("Message-ID: " + msgID + "\r\n")
	}
	sb.WriteString("From: " + from + "\r\n")
	sb.WriteString("To: " + to + "\r\n")
	sb.WriteString("Subject: " + subject + "\r\n")
	if dateHdr != "" {
		sb.WriteString("Date: " + dateHdr + "\r\n")
	}
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n\r\n")
	sb.WriteString(body + "\r\n")
	return []byte(sb.String())
}

func TestRunImportEMLAndMBOXWithDedupLabelsAndGBK(t *testing.T) {
	blobs, profileDir, cleanup := openImportTestEnv(t)
	defer cleanup()

	db, err := storage.OpenProfileDB(profileDir)
	if err != nil {
		t.Fatalf("OpenProfileDB: %v", err)
	}
	defer storage.CheckpointAndClose(db)

	acc, err := accounts.CreateLocalArchive(db, nil, accounts.CreateLocalArchiveRequest{
		Name: "Foxmail 历史归档",
	})
	if err != nil {
		t.Fatalf("CreateLocalArchive: %v", err)
	}
	if !accounts.IsLocalArchive(acc) || acc.SendMode != accounts.SendReceiveOnly {
		t.Fatalf("expected local archive receive-only account, got %+v", acc)
	}

	// 预先模拟一封 IMAP 已同步邮件，用来验证跨 IMAP 幂等去重
	existingRaw := makeTestEML("<overlap@example.com>", "Alice <alice@example.com>", "me@example.com", "Overlap Subject", "Mon, 01 Jan 2024 10:00:00 +0800", "Already synced")
	if _, created, err := syncer.IngestMessage(db, blobs, nil, syncer.IngestInput{
		AccountID:       acc.ID,
		AccountEmail:    acc.Email,
		RemoteMailboxID: acc.ID + ":INBOX",
		RemoteUID:       42,
		Folder:          "inbox",
		RawBytes:        existingRaw,
	}); err != nil || !created {
		t.Fatalf("seed IMAP message failed: created=%v err=%v", created, err)
	}

	srcDir := t.TempDir()
	workDir := filepath.Join(srcDir, "项目归档")
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	// 1. 重复的 IMAP 邮件
	_ = os.WriteFile(filepath.Join(workDir, "01-overlap.eml"), existingRaw, 0o600)

	// 2. 无 Message-ID 的 GBK 编码 Foxmail 风格老邮件（并放两份相同内容测试 SHA 去重）
	gbkSub, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("重要历史合同"))
	gbkBody, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("这是来自 Foxmail 的 GB18030 正文"))
	var gbkRaw []byte
	gbkRaw = append(gbkRaw, []byte("From: partner@corp.cn\r\nTo: me@example.com\r\nSubject: ")...)
	gbkRaw = append(gbkRaw, gbkSub...)
	gbkRaw = append(gbkRaw, []byte("\r\nDate: 2021-05-20 09:30:00 +0800\r\nContent-Type: text/plain; charset=gb18030\r\n\r\n")...)
	gbkRaw = append(gbkRaw, gbkBody...)
	_ = os.WriteFile(filepath.Join(workDir, "02-gbk.eml"), gbkRaw, 0o600)
	_ = os.WriteFile(filepath.Join(workDir, "03-gbk-dup.eml"), gbkRaw, 0o600)

	// 3. MBOX 文件包含 2 封邮件
	mboxBytes := strings.Join([]string{
		"From boss@corp.cn Thu May 20 11:00:00 2021",
		string(makeTestEML("<mbox-1@corp.cn>", "Boss <boss@corp.cn>", "me@example.com", "MBOX One", "Thu, 20 May 2021 11:00:00 +0800", "Mbox first")),
		"From boss@corp.cn Fri May 21 12:00:00 2021",
		string(makeTestEML("<mbox-2@corp.cn>", "Boss <boss@corp.cn>", "me@example.com", "MBOX Two", "Fri, 21 May 2021 12:00:00 +0800", "Mbox second")),
	}, "\r\n")
	_ = os.WriteFile(filepath.Join(srcDir, "history.mbox"), []byte(mboxBytes), 0o600)

	// 第一次全量导入
	req := ImportRequest{
		AccountID:          acc.ID,
		TargetFolder:       "archive",
		Paths:              []string{srcDir},
		MarkAsRead:         true,
		SkipDuplicates:     true,
		MapSubdirsToLabels: true,
		TagLabelName:       "Foxmail迁移",
	}
	snap := RunImport(context.Background(), "job-1", req, RunDeps{
		DB:           db,
		Blobs:        blobs,
		AccountEmail: acc.Email,
		BatchSize:    2,
		Workers:      2,
	})
	if snap.Status != StatusCompleted {
		t.Fatalf("expected completed, got %+v", snap)
	}
	if snap.ImportedCount != 3 || snap.SkippedDuplicate != 2 || snap.FailedCount != 0 {
		t.Fatalf("unexpected import counts: %+v", snap)
	}

	// 验证 FTS5 全文搜索、标签映射、默认已读、remote_uid=0 与本地操作不污染 IMAP 队列
	var ftsHits int
	if err := db.QueryRow(`SELECT COUNT(1) FROM messages_fts WHERE messages_fts MATCH '"历史合同"'`).Scan(&ftsHits); err != nil || ftsHits != 1 {
		t.Fatalf("expected GBK subject indexed in FTS5, hits=%d err=%v", ftsHits, err)
	}
	var labelCount int
	_ = db.QueryRow(`SELECT COUNT(1) FROM labels WHERE name IN ('Foxmail迁移', '项目归档', 'history')`).Scan(&labelCount)
	if labelCount != 3 {
		t.Fatalf("expected 3 auto-created labels, got %d", labelCount)
	}

	var unreadImported int
	_ = db.QueryRow(`SELECT COUNT(1) FROM messages WHERE account_id=? AND folder='archive' AND is_unread=1`, acc.ID).Scan(&unreadImported)
	if unreadImported != 0 {
		t.Fatalf("expected imported messages marked as read, got %d unread", unreadImported)
	}

	// 验证本地修改导入邮件不会写入 imap_op_queue
	var sampleID string
	_ = db.QueryRow(`SELECT id FROM messages WHERE account_id=? AND remote_uid=0 LIMIT 1`, acc.ID).Scan(&sampleID)
	if _, err := syncer.ToggleStarLocalAndQueue(db, []string{sampleID}, true); err != nil {
		t.Fatalf("ToggleStarLocalAndQueue: %v", err)
	}
	var opQueueCount int
	_ = db.QueryRow(`SELECT COUNT(1) FROM imap_op_queue`).Scan(&opQueueCount)
	if opQueueCount != 0 {
		t.Fatalf("expected 0 imap_op_queue rows for local imported mail, got %d", opQueueCount)
	}

	// 第二次重复导入：应全部跳过，0 新增（断点续导幂等性）
	snap2 := RunImport(context.Background(), "job-2", req, RunDeps{
		DB:           db,
		Blobs:        blobs,
		AccountEmail: acc.Email,
		BatchSize:    2,
		Workers:      2,
	})
	if snap2.Status != StatusCompleted || snap2.ImportedCount != 0 || snap2.SkippedDuplicate != 5 {
		t.Fatalf("expected idempotent re-import to skip all 5, got %+v", snap2)
	}
}
