package accounts

import (
	"sync"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

func TestAccountProxyPersistsModesVaultAuthCopyAndCascades(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = storage.CheckpointAndClose(db) }()
	vault, err := security.OpenVault("test-prof", dir)
	if err != nil {
		t.Fatal(err)
	}
	RegisterProxyRoutes(db, vault)
	defer ReleaseProxyRoutes(db)

	custom := config.AccountProxy{
		Mode:    config.ProxyModeCustom,
		Address: "socks5://proxy_user:secret_pass_99@localhost:1080",
	}
	a, err := Create(db, vault, ConnectRequest{Email: "a@gmail.com", Proxy: &custom})
	if err != nil {
		t.Fatal(err)
	}
	direct := config.AccountProxy{Mode: config.ProxyModeOff}
	b, err := Create(db, vault, ConnectRequest{Email: "b@gmail.com", Proxy: &direct})
	if err != nil {
		t.Fatal(err)
	}
	c, err := Create(db, vault, ConnectRequest{Email: "c@gmail.com"})
	if err != nil {
		t.Fatal(err)
	}

	// Sanitized LoadProxy 不泄露明文密码，但返回 hasPassword=true；运行时读取包含密码。
	sanitized, err := LoadProxyWithVault(db, vault, a.ID)
	if err != nil || sanitized.Password != "" || !sanitized.HasPassword || sanitized.Username != "proxy_user" || sanitized.Protocol != "socks5" || sanitized.Address != "localhost:1080" {
		t.Fatalf("Sanitized 账户代理异常: %+v, %v", sanitized, err)
	}
	rt, err := LoadProxyRuntime(db, vault, a.ID)
	if err != nil || rt.Password != "secret_pass_99" {
		t.Fatalf("Runtime 账户代理应从 Vault 解出密码: %+v, %v", rt, err)
	}
	if pB, err := LoadProxyWithVault(db, vault, b.ID); err != nil || !pB.IsDirect() {
		t.Fatalf("B 应保持强制直连模式: %+v, %v", pB, err)
	}
	if pC, err := LoadProxyWithVault(db, vault, c.ID); err != nil || pC.HasOverride() {
		t.Fatalf("C 应保持跟随工作空间: %+v, %v", pC, err)
	}

	// 从已有账户复制代理配置（含 Vault 密码）
	copied := config.AccountProxy{
		Mode:              config.ProxyModeCustom,
		Protocol:          "socks5",
		Address:           "localhost:1080",
		Username:          "proxy_user",
		CopyFromAccountID: a.ID,
	}
	if err := UpdateProxyWithVault(db, vault, c.ID, copied); err != nil {
		t.Fatal(err)
	}
	if rtC, err := LoadProxyRuntime(db, vault, c.ID); err != nil || rtC.Password != "secret_pass_99" {
		t.Fatalf("复制已有账户代理应同步写入 Vault 密码: %+v, %v", rtC, err)
	}

	// 并发 AccountRoute 与 UpdateProxy 无死锁回归测试
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _ = AccountRoute(db, a.ID)
		}()
		go func(idx int) {
			defer wg.Done()
			next := config.AccountProxy{Mode: config.ProxyModeOff}
			if idx%2 == 0 {
				next = config.AccountProxy{Mode: config.ProxyModeCustom, Protocol: "http", Address: "127.0.0.1:7890"}
			}
			_ = UpdateProxyWithVault(db, vault, a.ID, next)
		}(i)
	}
	wg.Wait()

	// 删除账户应级联清理 SQLite 记录与 Vault 代理密码
	if err := Remove(db, vault, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, exists := vault.Get(VaultProxyPassKey(c.ID)); exists {
		t.Fatal("删除邮箱后 Vault 中的代理密码必须一并清除")
	}
}
