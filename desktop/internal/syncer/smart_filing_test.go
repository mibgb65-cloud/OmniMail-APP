package syncer

import (
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"testing"
	"time"
)

func TestSmartFilingByDirectionAndRemoteMirror(t *testing.T) {
	db := unreadFixture(t, 0)
	ctx := t.Context()
	if err := mailfolders.Configure(ctx, db, "a", true, false); err == nil {
		t.Fatal("空目录允许启用")
	}
	boxes := []mailproto.DiscoveredMailbox{{LocalFolder: "custom", RemoteName: "客户/报价", Delimiter: "/"}, {LocalFolder: "custom", RemoteName: "客户/Atlas", Delimiter: "/"}}
	if err := mailfolders.Reconcile(ctx, db, "a", boxes, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := mailfolders.Configure(ctx, db, "a", true, false); err != nil {
		t.Fatal(err)
	}
	prefs, err := mailfolders.Preferences(ctx, db)
	if err != nil || len(prefs) != 2 || prefs[0].Count != 2 || !prefs[0].Incoming || prefs[0].Outgoing || prefs[1].Count != 0 {
		t.Fatal(prefs, err)
	}
	var uid uint32
	ingest := func(account, folder string, source IngestSource, subject, body, rfc string) string {
		t.Helper()
		uid++
		in := IngestInput{AccountID: account, Folder: folder, RemoteMailboxID: account + ":" + folder, RemoteUID: uid, Source: source, ReceivedAt: time.Now().Add(time.Minute), Parsed: &mailproto.ParsedEmail{Subject: subject, BodyText: body, RFCMessageID: rfc}}
		id, created, err := IngestMessage(db, nil, nil, in)
		if err != nil || id == "" {
			t.Fatal(id, err)
		}
		if dup, fresh, err := IngestMessage(db, nil, nil, in); err != nil || fresh || dup != id {
			t.Fatal("重复入库", dup, err)
		}
		if !created && id != "mirror" {
			t.Fatal("未新增", id)
		}
		var target string
		if err = db.QueryRow("SELECT folder FROM messages WHERE id=?", id).Scan(&target); err != nil {
			t.Fatal(err)
		}
		return target
	}
	for _, s := range []IngestSource{IngestSourceBackfill, IngestSourceInitial, ""} {
		if ingest("a", "inbox", s, "本周报价", "", "") != "inbox" {
			t.Fatal("历史邮件被移动")
		}
	}
	if ingest("b", "inbox", IngestSourceIncremental, "报价", "", "") != "inbox" {
		t.Fatal("跨账户移动")
	}
	if ingest("a", "inbox", IngestSourceIncremental, "本周报价", "", "") != boxes[0].LocalFolder {
		t.Fatal("收信未命中")
	}
	if ingest("a", "sent", IngestSourceIncremental, "交付", "Project Atlas", "") != "sent" {
		t.Fatal("发信开关失效")
	}
	preview, err := mailfolders.Preview(ctx, db, "a")
	if err != nil || len(preview) != 4 {
		t.Fatal(preview, err)
	}
	checkCount(t, db, "SELECT count(*) FROM imap_op_queue", 1)
	if err = mailfolders.Configure(ctx, db, "a", false, true); err != nil {
		t.Fatal(err)
	}
	if ingest("a", "sent", IngestSourceIncremental, "交付", "Project Atlas", "") != boxes[1].LocalFolder {
		t.Fatal("发信未命中")
	}
	mustHistoryExec(t, db, `INSERT INTO messages(id,account_id,thread_id,rfc_message_id,folder,sent_at,received_at) VALUES ('mirror','a','th','local@test','sent',1,?)`, time.Now().Add(time.Second).UnixMilli())
	mustHistoryExec(t, db, `INSERT INTO outbox_jobs(id,account_id,message_id,raw_mime_sha256,state,not_before_at,created_at,updated_at) VALUES ('job','a','mirror','raw','sent',0,0,0)`)
	mustHistoryExec(t, db, `CREATE TRIGGER fail_move BEFORE INSERT ON imap_op_queue BEGIN SELECT RAISE(ABORT,'queue error'); END`)
	_, _, err = IngestMessage(db, nil, nil, IngestInput{
		AccountID: "a", Folder: "sent", RemoteUID: uid + 1, RemoteMailboxID: "a:sent", Source: IngestSourceIncremental,
		Parsed: &mailproto.ParsedEmail{RFCMessageID: "local@test", Subject: "报价"},
	})
	if err == nil {
		t.Fatal("归类入队错误被吞掉")
	}
	checkCount(t, db, `SELECT count(*) FROM messages WHERE rfc_message_id='local@test'`, 1)
	checkCount(t, db, `SELECT count(*) FROM messages WHERE id='mirror' AND remote_uid=0 AND folder='sent'`, 1)
	mustHistoryExec(t, db, `DROP TRIGGER fail_move`)
	if ingest("a", "sent", IngestSourceIncremental, "报价", "", "local@test") != boxes[0].LocalFolder {
		t.Fatal("本机镜像绑定 UID 后没有移动")
	}
	checkCount(t, db, "SELECT count(*) FROM imap_op_queue WHERE op_type='move' AND remote_uid>0", 3)
}

func TestFilingAmbiguityAndRulePriority(t *testing.T) {
	folders := []mailfolders.Folder{}
	for _, path := range []string{"客户/报价", "供应商/报价", "CAT", "订单"} {
		folders = append(folders, mailfolders.Folder{ID: mailfolders.ID("a", path), Path: path, Delimiter: "/", Present: true, Selectable: true})
	}
	for _, c := range []struct{ headline, text, want string }{
		{"报价", "", ""}, {"报价", "客户回传", "客户/报价"},
		{"", "catapult", ""}, {"cat approval", "", "CAT"},
		{"项目ＣＡＴ进度", "", "CAT"}, {"项目cat1进度", "", ""},
		{"", "附件是订单", "订单"}, {"订单", "cat approval", "订单"},
		{"", "收到。\n> 订单", ""},
	} {
		f, _ := mailfolders.Match(folders, c.headline, c.text, "")
		if f.Path != c.want {
			t.Error(c, f.Path)
		}
	}
	in := IngestInput{Source: IngestSourceIncremental, RemoteUID: 1, RemoteMailboxID: "a:INBOX", Folder: "inbox"}
	for _, d := range []PreIngestDecision{{OverrideFolder: "spam"}, {HitRuleIDs: []string{"a"}}, {SecurityJSON: "warning"}} {
		if target := smartFolder(nil, in, d, 0); target != "" {
			t.Fatal("覆盖了已有规则")
		}
	}
}
