package mailimport

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/syncer"
)

func TestLegacyOutlookIdentityPreservesLocation(t *testing.T) {
	sess, accounts := clientSession(t)
	const oldID = "prefix@example.test@relay.example.test"
	key := strings.Repeat("b", 64)
	id := mailproto.ArchiveMessageID(oldID)
	if id == "" || id == oldID {
		t.Fatal("测试需要不规范的编号")
	}
	commit := func(account, job, header string) batchCommitResult {
		t.Helper()
		index, err := loadDedupIndex(t.Context(), sess.DB, account, true)
		if err != nil {
			t.Fatal(err)
		}
		work := make(chan rawWorkItem, 1)
		raw := makeTestEML("<"+header+">", "source@example.test", "receiver@example.test", "Subject", "", "Body")
		work <- rawWorkItem{raw: raw, pst: &pstSource{key: key, path: "INBOX"}}
		close(work)
		ready := make(chan preparedWork, 1)
		runPrepareWorker(t.Context(), work, ready, sess.Blobs, index, prepareOptions{accountID: account, keepFolders: true})
		snap := JobSnapshot{AccountID: account, JobID: job, TargetFolder: "inbox"}
		out, err := commitPreparedBatch(t.Context(), sess.DB, &snap, false, []preparedMessage{(<-ready).msg}, index, nil, "")
		if err != nil || len(out.failures) != 0 {
			t.Fatal(err, out.failures)
		}
		return out
	}
	if out := commit(accounts[0], "initial", oldID); len(out.importedIDs) != 1 {
		t.Fatal("旧版邮件没有保存")
	}
	if _, err := sess.DB.Exec("UPDATE messages SET folder='archive', is_starred=1 WHERE account_id=? AND rfc_message_id=''", accounts[0]); err != nil {
		t.Fatal(err)
	}
	if out := commit(accounts[1], "other", id); len(out.importedIDs) != 1 {
		t.Fatal("另一个邮箱的相同邮件被跳过")
	}
	for range 2 {
		if out := commit(accounts[0], "retry", id); out.skipped != 1 || len(out.importedIDs) != 0 {
			t.Fatal("复导生成了重复邮件")
		}
	}
	var total, repaired, preserved int
	err := sess.DB.QueryRow(`SELECT count(*),sum(m.rfc_message_id=?),sum(m.folder='archive' AND m.is_starred AND p.job_id='initial')
 FROM messages m JOIN pst_messages p ON p.message_id=m.id`, id).Scan(&total, &repaired, &preserved)
	if err != nil || total != 2 || repaired != 2 || preserved != 1 {
		t.Fatal("未补全编号或改变了用户的整理结果", err, total, repaired, preserved)
	}
}

func TestPSTCompletesOnlyMissingAttachments(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		more, moved, sameBatch bool
	}{
		{"同一份附件不能补齐缺失文件", false, false, false},
		{"同一批次找到完整邮件", true, false, true},
		{"用户已移动的邮件只补齐本机副本", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sess, _ := imapImportSession(t)
			db := sess.DB
			index, err := loadDedupIndex(t.Context(), db, "a", true)
			if err != nil {
				t.Fatal(err)
			}
			save := func(job string, incomplete bool, files ...string) batchCommitResult {
				t.Helper()
				raw := string(makeTestEML("<copy@example.test>", "sender@example.test", "test@example.test", "Copy", "Fri, 21 May 2021 12:00:00 +0800", "Content"))
				raw = strings.Replace(raw, "Content-Type:", "Content-Type: multipart/mixed; boundary="+job+"\r\n\r\n--"+job+"\r\nContent-Type:", 1)
				for _, file := range files {
					raw += "--" + job + "\r\nContent-Type: text/plain\r\nContent-Disposition: attachment; filename=" + file + ".txt\r\n\r\n" + file + "\r\n"
				}
				raw += "--" + job + "--\r\n"
				opts := prepareOptions{accountID: "a", completeCopy: !incomplete, keepFolders: true}
				item := prepareRawMessage(sess.Blobs, index, opts, "sample", []byte(raw), time.Time{}, "")
				item.flags.incomplete, item.path = incomplete, "INBOX"
				if !incomplete {
					item.pst = &pstSource{key: "stable", path: item.path}
				}
				snap := JobSnapshot{AccountID: "a", JobID: job, TargetFolder: "inbox", UploadRequested: tc.moved && !incomplete}
				out, err := commitPreparedBatch(t.Context(), db, &snap, false, []preparedMessage{item}, index, nil, "")
				if err != nil || len(out.failures) != 0 {
					t.Fatal(err, out.failures)
				}
				return out
			}
			first := save("old", true, "one")
			if len(first.importedIDs) != 1 {
				t.Fatal("未能创建原始副本")
			}
			if tc.moved {
				if _, err = syncer.MoveFolderLocalAndQueue(db, first.importedIDs, "archive"); err != nil {
					t.Fatal(err)
				}
			}
			if !tc.sameBatch {
				index, err = loadDedupIndex(t.Context(), db, "a", true)
				if err != nil {
					t.Fatal(err)
				}
			}
			files := []string{"one"}
			if tc.more {
				files = append(files, "two")
			}
			result := save("new", false, files...)
			var job, key, folder string
			var incomplete bool
			err = db.QueryRow(`SELECT p.job_id,p.fingerprint,m.folder,p.incomplete FROM messages m JOIN pst_messages p ON p.message_id=m.id WHERE m.id=?`, first.importedIDs[0]).Scan(&job, &key, &folder, &incomplete)
			if err != nil || incomplete == tc.more || (result.updated == 1) != tc.more || tc.more && key != "stable" {
				t.Fatal("补齐结果错误", err, incomplete, result.updated)
			}
			if tc.moved && (job == "new" || folder != "archive") {
				t.Fatal("用户移动过的邮件被加入直接上传范围")
			}
		})
	}
}
