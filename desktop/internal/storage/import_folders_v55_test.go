package storage

import "testing"

func TestImportFolderMigration(t *testing.T) {
	db := openLegacyDB(t, t.TempDir(), 36)
	if _, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES ('a','Test','T','test@example.test','imap','IMAP','imap','localhost',143,'NONE','localhost',25,'NONE',1);
 INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('thread','a','old',1);
 INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,updated_at) VALUES('a:客户','a','客户','imap:remote',1);
 INSERT INTO imap_folders VALUES('a:客户','/',1,1,1,1);
 INSERT INTO pst_folders(id,account_id,path,job_id,cloud_id) VALUES ('parent','a','Outlook - A','job',''),
 ('in','a','Outlook - A/Inbox','job',''),('sent','a','Outlook - A/已发送','job',''),
 ('deleted','a','Outlook - A/已删除邮件','job',''),('junk','a','Outlook - A/Junk','job',''),
 ('one','a','Outlook - A/客户/订单','job',''),('two','a','Outlook - B/客户/订单','job',''),
 ('client','a','Outlook - A/客户','job',''),('pending','a','Outlook - A/等待','job',''),
 ('bound','a','Outlook - A/云端','job','cloud'),('note','a','Outlook - A/Notes','job',''),
 ('empty','a','Outlook - A/Calendar','job',''),
 ('root','a','Outlook - C/根目录 - 邮箱','job',''),
 ('tree','a','Outlook - C/根目录 - 邮箱/IPM_SUBTREE','job',''),
 ('main','a','Outlook - C/根目录 - 邮箱/IPM_SUBTREE/收件箱','job',''),
 ('draft','a','Outlook - C/根目录 - 邮箱/IPM_SUBTREE/草稿 (仅限于此计算机)','job',''),
 ('sub','a','Outlook - C/根目录 - 邮箱/IPM_SUBTREE/客户/订单','job',''),
 ('sync','a','Outlook - C/根目录 - 邮箱/IPM_SUBTREE/同步问题 (仅限于此计算机)/本地故障','job','');
 INSERT INTO messages(id,account_id,thread_id,folder,sent_at,received_at) SELECT id,'a','thread',id,1,1 FROM pst_folders WHERE id NOT IN ('empty','root','tree','sync');
 INSERT INTO pst_messages(message_id,folder_id,job_id,fingerprint) SELECT id,id,'job',id FROM messages;
 UPDATE threads SET unread_count=(SELECT count(*) FROM messages);
 UPDATE messages SET folder='archive' WHERE id='sent';
 UPDATE messages SET remote_mailbox_id='a:云端',remote_uid=1 WHERE id='bound';
 UPDATE pst_messages SET pending_box='a:等待' WHERE message_id='pending';`); err != nil {
		t.Fatal(err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	if err := migrateImportFolders(db); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"parent": "inbox", "in": "inbox", "sent": "archive", "one": "one", "two": "one", "pending": "pending",
		"deleted": "trash", "junk": "spam",
		"bound": "bound", "note": "note", "client": "imap:remote", "main": "inbox", "draft": "drafts", "sub": "one",
	} {
		var folder, source, kind string
		err := db.QueryRow(`SELECT m.folder,p.folder_id,p.kind FROM messages m JOIN pst_messages p ON p.message_id=m.id WHERE m.id=?`, id).Scan(&folder, &source, &kind)
		if err != nil || folder != want || kind != "pst" || (id != "sent" && source != folder) {
			t.Fatal(id, folder, source, kind, err)
		}
	}
	var n int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM messages)-unread_count FROM threads WHERE id='thread'`).Scan(&n); err != nil || n != 2 {
		t.Fatal("迁移后的会话未读数包含垃圾邮件或回收站", n, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM pst_folders WHERE path IN ('客户/订单','Notes','Outlook - A/云端','Outlook - A/等待')`).Scan(&n); err != nil || n != 4 {
		t.Fatal(n, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM pst_folders`).Scan(&n); err != nil || n != 4 {
		t.Fatal("残留目录", n, err)
	}
	if _, err := db.Exec(`DELETE FROM messages WHERE id='in'`); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM pst_messages WHERE message_id='in'`).Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	assertIntegrity(t, db)
}
