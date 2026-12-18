package mcpserver

import "testing"

func TestPluginKeyValidation(t *testing.T) {
	prof, _, mgr, _, port := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	for _, transport := range []string{TransportMCP, TransportAPI} {
		res, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{Name: "test", Transport: transport, AllowedAccountIDs: []string{"acc-work"}}, mgr.EndpointURL(port))
		if err != nil {
			t.Fatal(err)
		}
		id := res.Client.ID
		_, err = ValidatePluginKey(sess.DB, id, res.PlainToken, sess.Meta.ID)
		if (err == nil) != (transport == TransportMCP) {
			t.Fatal("客户端接入类型未隔离")
		}
		if _, err = ValidatePluginKey(sess.DB, id, res.PlainToken, "other"); err == nil {
			t.Fatal("工作空间不匹配")
		}
		if _, err = ValidatePluginKey(sess.DB, id, res.PlainToken+"x", sess.Meta.ID); err == nil {
			t.Fatal("无效授权被接受")
		}
		if err = RevokeClientKey(sess.DB, id); err != nil {
			t.Fatal(err)
		}
		if _, err = ValidatePluginKey(sess.DB, id, res.PlainToken, sess.Meta.ID); err == nil {
			t.Fatal("撤销后仍可安装")
		}
	}
}
