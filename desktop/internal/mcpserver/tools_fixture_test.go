package mcpserver

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

func seedTestAccountsAndMails(t *testing.T, db *sql.DB) {
	t.Helper()
	now := time.Now().UnixMilli()
	stmts := []string{
		fmt.Sprintf(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,is_default,send_mode,created_at)
			VALUES ('acc-work','企业邮箱','企','alex@company.com','tencent_exmail','腾讯企业邮','password','imap.exmail.qq.com',993,'tls','smtp.exmail.qq.com',465,'tls',1,'smtp',%d)`, now),
		fmt.Sprintf(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,is_default,send_mode,created_at)
			VALUES ('acc-priv','个人邮箱','个','priv@gmail.com','gmail','Gmail','oauth','imap.gmail.com',993,'tls','smtp.gmail.com',465,'tls',0,'smtp',%d)`, now),
		fmt.Sprintf(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,is_default,send_mode,created_at)
			VALUES ('acc-muse','Muse 会话','M','agent@muse.ai','muse','Muse Mail','oauth','muse.ai',443,'tls','muse.ai',443,'tls',0,'receive-only',%d)`, now),
		fmt.Sprintf(`INSERT INTO threads(id,account_id,subject,snippet,last_msg_at,msg_count,unread_count) VALUES
			('thr-normal','acc-work','Q4 商务合同与续约排期确认','附件条款已核对',%d,1,1),
			('thr-otp','acc-work','安全登录验证码通知','您的验证码是 839204',%d,1,1),
			('thr-phish','acc-work','紧急财务汇款通知','点击修复账号',%d,1,1),
			('thr-key','acc-work','服务器部署凭据','私钥内容',%d,1,1),
			('thr-priv','acc-priv','私人账单','私人内容',%d,1,1)`, now, now, now, now, now),
		fmt.Sprintf(`INSERT INTO messages(id,account_id,thread_id,rfc_message_id,folder,sender_name,sender_email,to_json,subject,snippet,body_text,body_html_sanitized,sent_at,received_at,is_unread,has_attachments)
			VALUES ('m-normal','acc-work','thr-normal','<msg-1@partner.io>','inbox','Sarah','sarah@partner.io','[{"name":"Alex","email":"alex@company.com"}]','Q4 商务合同与续约排期确认','条款无误','Sarah 你好，合同条款无误。','<p><b>HTML</b></p>',%d,%d,1,1)`, now, now),
		`INSERT INTO attachments(id,message_id,filename,ext,mime_type,size_bytes,status) VALUES ('att-1','m-normal','contract.pdf','pdf','application/pdf',2048,'ready')`,
		fmt.Sprintf(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,snippet,body_text,sent_at,received_at)
			VALUES ('m-otp','acc-work','thr-otp','inbox','Auth','no-reply@service.io','安全登录验证码通知','您的验证码为 839204','您好，您的登录验证码为 839204，5 分钟内有效。',%d,%d)`, now, now),
		fmt.Sprintf(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,snippet,body_text,security_json,sent_at,received_at)
			VALUES ('m-phish','acc-work','thr-phish','inbox','Evil','spoof@evil.test','紧急财务汇款','立即点击','请立即转账','{"level":"danger","title":"高危钓鱼"}',%d,%d)`, now, now),
		fmt.Sprintf(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,snippet,body_text,sent_at,received_at)
			VALUES ('m-key','acc-work','thr-key','inbox','Ops','ops@company.com','部署密钥','私钥','-----BEGIN RSA PRIVATE KEY----- secret',%d,%d)`, now, now),
		fmt.Sprintf(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,snippet,body_text,sent_at,received_at)
			VALUES ('m-priv','acc-priv','thr-priv','inbox','Bank','bank@priv.io','私人账单','机密','私人机密内容',%d,%d)`, now, now),
		fmt.Sprintf(`INSERT INTO contacts(id,name,email,company,title,groups_json,mail_count,last_contact_at,updated_at)
			VALUES ('c-1','Sarah Chen','sarah@partner.io','Partner Inc','VP','[]',5,%d,%d)`, now, now),
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("写入种子数据失败: %v\nSQL=%s", err, s)
		}
	}
}

func postMcpRPC(t *testing.T, url, token string, payload map[string]any) (int, http.Header, map[string]any) {
	t.Helper()
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("HTTP POST /mcp 请求失败: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var out map[string]any
	if len(body) > 0 {
		_ = json.Unmarshal(body, &out)
	}
	return resp.StatusCode, resp.Header, out
}

func callMcpTool(t *testing.T, url, token, name string, args map[string]any) (string, bool) {
	t.Helper()
	code, _, rpc := postMcpRPC(t, url, token, map[string]any{
		"jsonrpc": "2.0", "id": 10, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args},
	})
	if code != http.StatusOK {
		t.Fatalf("tools/call %s HTTP 状态码异常: %d rpc=%v", name, code, rpc)
	}
	resMap, _ := rpc["result"].(map[string]any)
	isErr, _ := resMap["isError"].(bool)
	content, _ := resMap["content"].([]any)
	if len(content) == 0 {
		return "", isErr
	}
	blk, _ := content[0].(map[string]any)
	txt, _ := blk["text"].(string)
	return txt, isErr
}
