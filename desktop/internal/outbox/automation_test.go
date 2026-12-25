package outbox

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/automation"
	"omnimail/internal/conditions"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func registerCheck(t *testing.T, sess *profilemgr.Session, kind string, nodes ...conditions.Condition) automation.Task {
	t.Helper()
	task, err := automation.Save(sess.Ctx, sess.DB, automation.Task{Enabled: true, Name: kind, Workflow: &automation.Workflow{Event: "before_send", Conditions: nodes, Actions: []automation.Action{{Type: kind, Target: "核对收件人"}}}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func TestDraftPreflightBindsVersionWithOrWithoutChecks(t *testing.T) {
	sess := openTestOutboxSession(t)
	s := NewScheduler(nil, nil)
	list, err := accounts.List(sess.DB, sess.Vault)
	if err != nil {
		t.Fatal(err)
	}
	d, err := SaveDraft(sess.DB, ComposeDraftState{AccountID: list[0].ID, Subject: "审核", Body: "请核对", To: []string{"client@vendor.test"}, Bcc: []string{"bcc@vendor.test"}})
	if err != nil {
		t.Fatal(err)
	}
	send := func(token string) error {
		_, err := s.SendDraft(sess, SendDraftRequest{DraftID: d.ID, ProfileID: sess.Meta.ID, CheckVersion: token, MinUndoSeconds: 120})
		return err
	}
	if _, err := SaveAndCheck(sess, "other", d); err == nil {
		t.Fatal("跨工作空间保存了待发送草稿")
	}
	prepared, err := SaveAndCheck(sess, sess.Meta.ID, d)
	initial := prepared.Check
	d = prepared.Saved
	if err != nil || initial.Version == "" {
		t.Fatal(initial, err)
	}
	oldVersion := DraftVersion(d)
	d.Body = "已修订"
	if d, err = SaveDraft(sess.DB, d); err != nil {
		t.Fatal(err)
	}
	if _, err := checkDraftVersion(sess, d.ID, oldVersion); err == nil {
		t.Fatal("预检接受了不同版本的草稿")
	}
	if send(initial.Version) == nil {
		t.Fatal("发出了复核后修改的草稿")
	}
	registerCheck(t, sess, "warn", conditions.Condition{Field: "recipient", Operator: "equals", Value: "bcc@vendor.test"})
	checkTask := registerCheck(t, sess, "confirm", conditions.Condition{Field: "bcc", Operator: "ends_with", Value: "@vendor.test"})
	check, err := checkDraftVersion(sess, d.ID, DraftVersion(d))
	if err != nil || len(check.Confirmations) != 1 || len(check.Warnings) != 1 || check.Version == "" {
		t.Fatal(check, err)
	}
	if send("") == nil {
		t.Fatal("未经确认发出")
	}
	checkTask.Name = "复查"
	if _, err = automation.Save(sess.Ctx, sess.DB, checkTask, time.Now()); err != nil {
		t.Fatal(err)
	}
	if send(check.Version) == nil {
		t.Fatal("接受了过期的规则确认")
	}
	block := registerCheck(t, sess, "block", conditions.Condition{Field: "subject", Value: "审核"})
	check, err = checkDraftVersion(sess, d.ID, DraftVersion(d))
	if err != nil || len(check.Blocks) != 1 || send(check.Version) == nil {
		t.Fatal(check, err)
	}
	if err = automation.Delete(sess.Ctx, sess.DB, block.ID, 1); err != nil {
		t.Fatal(err)
	}
	if jobs, err := ListJobs(sess.DB, "all"); err != nil || len(jobs) != 0 {
		t.Fatal(jobs, err)
	}
	check, err = checkDraftVersion(sess, d.ID, DraftVersion(d))
	if err != nil {
		t.Fatal(err)
	}
	if err = send(check.Version); err != nil {
		t.Fatal(err)
	}
	if send(check.Version) == nil {
		t.Fatal("重复入队")
	}
	if jobs, err := ListJobs(sess.DB, "all"); err != nil || len(jobs) != 1 {
		t.Fatal(jobs, err)
	}
	history, err := automation.History(sess.Ctx, sess.DB)
	if err != nil || len(history) != 2 || history[0].Event != "before_send" || history[0].Status != "completed" {
		t.Fatal(history, err)
	}
}

func TestDirectAndApprovedMailRespectSendChecks(t *testing.T) {
	sess := openTestOutboxSession(t)
	s := NewScheduler(nil, nil)
	list, _ := accounts.List(sess.DB, sess.Vault)
	acc := list[0]
	registerCheck(t, sess, "block", conditions.Condition{Field: "recipient", Operator: "ends_with", Value: "@vendor.test"})
	_, err := s.EnqueueDirect(sess, acc.ID, mailproto.BuildMessageInput{FromEmail: acc.Email, To: []string{"client@vendor.test"}, Subject: "自动通知"})
	if err == nil || !strings.Contains(err.Error(), "阻止") {
		t.Fatal("直接发件绕过检查", err)
	}
	d, err := SaveDraft(sess.DB, ComposeDraftState{AccountID: acc.ID, Subject: "审批", Body: "请核对", To: []string{"client@vendor.test"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.sendDraft(sess, SendDraftRequest{DraftID: d.ID}, &approvedDraft{draft: d.ID, from: acc.Email, version: DraftVersion(d)})
	if err == nil || !strings.Contains(err.Error(), "阻止") {
		t.Fatal("审批发件绕过检查", err)
	}
	if jobs, err := ListJobs(sess.DB, "all"); err != nil || len(jobs) > 0 {
		t.Fatal(jobs, err)
	}
}

func TestSentHookKeepsFilesAfterDraftDeletion(t *testing.T) {
	sess := openTestOutboxSession(t)
	s := NewScheduler(nil, nil)
	list, _ := accounts.List(sess.DB, sess.Vault)
	file, err := SaveDraftAttachmentBytes(sess, "doc", "报价.pdf", "application/pdf", "QUJD")
	if err != nil {
		t.Fatal(err)
	}
	w := automation.Workflow{Event: "sent", Conditions: []conditions.Condition{{Field: "attachment_ext", Operator: "equals", Value: "pdf"}, {Field: "attachment_size", Operator: "gte", Value: "3"}}, Actions: []automation.Action{{Type: "notify"}}}
	if _, err = automation.Save(sess.Ctx, sess.DB, automation.Task{Name: "附件", Workflow: &w, Enabled: true}, time.Now()); err != nil {
		t.Fatal(err)
	}
	d, err := SaveDraft(sess.DB, ComposeDraftState{ID: "doc", Attachments: []DraftAttachmentDTO{file}, AccountID: list[0].ID, To: []string{"peer@vendor.test"}})
	if err != nil {
		t.Fatal(err)
	}
	job, err := s.SendDraft(sess, SendDraftRequest{DraftID: d.ID, MinUndoSeconds: 120})
	if err != nil {
		t.Fatal(err)
	}
	markDelivered(sess.DB, dueJobRow{id: job.ID, msgID: job.MessageID}, time.Now().UnixMilli())
	if err = DeleteDraft(sess.DB, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = automation.Dispatch(sess.Ctx, sess.DB, time.Now()); err != nil {
		t.Fatal(err)
	}
	result, err := automation.Claim(sess.Ctx, sess.DB, "")
	if err != nil || result == nil || result.Status != "completed" || result.MailID != job.MessageID {
		t.Fatal(result, err)
	}
}
