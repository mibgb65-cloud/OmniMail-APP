package services

import (
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/storage"
)

func TestOAuthProxyBindsKnownMailboxBeforeTokenExchange(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	custom := config.AccountProxy{Mode: config.ProxyModeCustom, Protocol: "socks5", Address: "127.0.0.1:1080"}
	acc, err := accounts.Create(db, nil, accounts.ConnectRequest{
		Email: "fixture-a@gmail.com", Provider: "gmail", Proxy: &custom,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := oauthProxyTarget(db, "gmail", "", "", nil); apperr.CodeOf(err) != apperr.CodeOAuthMailboxRequired {
		t.Fatalf("无法选定账户时应在换令牌前阻止: %v", err)
	}
	inherit := config.AccountProxy{Mode: config.AccountProxyInherit}
	id, email, policy, err := oauthProxyTarget(db, "gmail", acc.Email, "", &inherit)
	if err != nil || id != acc.ID || email != acc.Email || policy != custom {
		t.Fatalf("重授权应使用该邮箱已经保存的代理: %s %s %+v %v", id, email, policy, err)
	}
	if !verifyOAuthProxyTarget(db, acc.Email, id, custom) ||
		verifyOAuthProxyTarget(db, acc.Email, id, inherit) ||
		verifyOAuthProxyTarget(db, "fixture-b@gmail.com", id, custom) {
		t.Fatal("只有目标邮箱与已保存策略均一致时才允许继续")
	}
	if _, _, p, err := oauthProxyTarget(db, "gmail", "fixture-b@gmail.com", "", &inherit); err != nil || p != inherit {
		t.Fatalf("另一个邮箱仍可使用继承策略: %+v %v", p, err)
	}
	// 新账号已显式配置专用代理时，无需预先填写邮箱地址即可发起 OAuth
	newCustom := config.AccountProxy{Mode: config.ProxyModeCustom, Protocol: "http", Address: "127.0.0.1:7890"}
	if _, _, p, err := oauthProxyTarget(db, "gmail", "", "", &newCustom); err != nil || !p.IsDedicated() {
		t.Fatalf("显式指定专用代理的新增 OAuth 不应强制预填邮箱: %+v %v", p, err)
	}
	// Gmail 点号与 googlemail 别名规范化应命中原账户
	if !sameOAuthMailbox("gmail", "fixture.a@googlemail.com", "fixturea@gmail.com") {
		t.Fatal("Gmail 规范化比对失败")
	}
}
