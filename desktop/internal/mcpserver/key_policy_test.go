package mcpserver

import (
	"testing"

	"omnimail/internal/apperr"
)

func TestKeyCreationRejectsImplicitOrUnsupportedGrants(t *testing.T) {
	prof, _, mgr, _, port := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	tests := []CreateClientKeyRequest{
		{Transport: TransportMCP},
		{Transport: TransportMCP, AllAccounts: true, AllowedAccountIDs: []string{"acc-work"}},
		{Transport: TransportMCP, AllowedAccountIDs: []string{"acc-outside"}},
		{Transport: TransportMCP, AllowedAccountIDs: []string{"acc-muse"}},
		{Transport: TransportMCP, AllowedAccountIDs: []string{"acc-work"}, Scopes: []string{ScopeReadContacts}},
		{Transport: TransportMCP, AllAccounts: true, SendPolicy: SendPolicyApproval},
		{Transport: TransportMCP, AllAccounts: true, Scopes: []string{ScopeSendMail}, SendPolicy: SendPolicyDirectControlled},
		{Transport: TransportAPI, AllAccounts: true, Scopes: []string{ScopeWriteDraft}},
		{Transport: TransportAPI, AllAccounts: true, Scopes: []string{ScopeReadBody}, AllowOTPPlaintext: true},
		{AllAccounts: true},
	}
	for i, req := range tests {
		req.Name = "Test integration"
		if _, err := CreateClientKey(sess.DB, sess.Meta.ID, req, mgr.EndpointURL(port)); apperr.CodeOf(err) != apperr.CodeInvalidInput {
			t.Errorf("用例 %d 应拒绝签发: %v", i, err)
		}
	}
	apiKey, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{
		Name: "Test API", Transport: TransportAPI, AllAccounts: true,
	}, mgr.EndpointURL(port))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateClientKey(sess.DB, UpdateClientKeyRequest{
		ID: apiKey.Client.ID, Name: apiKey.Client.Name, AllAccounts: true, Scopes: []string{ScopeWriteDraft},
	}); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("编辑 API 密钥时同样不能增加写入权限")
	}
}
