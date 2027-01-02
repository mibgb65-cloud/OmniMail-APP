package clients

import (
	"bytes"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"howett.net/plist"
)

// Apple Mail 旧版账户列表和新版签名映射均使用存储目录标识。地址冲突时保留为独立来源。
func appleAddresses(version string) map[string]string {
	owners := make(map[string]string)
	var config struct {
		MailAccounts []struct {
			AccountPath, AccountUUID, UniqueID, UserName string
			EmailAddresses                               []string
		}
	}
	if loadAccountPlist(version, "Accounts.plist", &config) {
		for _, account := range config.MailAccounts {
			id := account.AccountUUID
			if id == "" {
				id = account.UniqueID
			}
			if id == "" && account.AccountPath != "" {
				id = filepath.Base(account.AccountPath)
			}
			if id != "" && filepath.Base(id) == id {
				addServer(owners, strings.ToLower(id), account.UserName, account.EmailAddresses)
			}
		}
	}
	var byID map[string]struct{ AccountURL string }
	if loadAccountPlist(version, filepath.Join("Signatures", "AccountsMap.plist"), &byID) {
		for id, config := range byID {
			address, err := url.Parse(config.AccountURL)
			if err != nil || address.User == nil || address.Host == "" {
				continue
			}
			switch address.Scheme {
			case "imap", "imaps", "pop", "pops", "pop3", "ews", "exchange":
				if email := addressFromName(address.User.Username()); email != "" {
					addServer(owners, strings.ToLower(id), email, nil)
				}
			}
		}
	}
	return owners
}

func loadAccountPlist(version, name string, target any) bool {
	file, err := os.OpenInRoot(version, filepath.Join("MailData", name))
	if err != nil {
		return false
	}
	defer file.Close()
	const limit = 4 << 20
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(raw) > limit || (!bytes.HasPrefix(raw, []byte("bplist00")) && !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("<"))) {
		return false
	}
	_, err = plist.Unmarshal(raw, target)
	return err == nil
}
