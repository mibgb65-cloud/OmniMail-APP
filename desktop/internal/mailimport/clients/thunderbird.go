package clients

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 只提取服务器目录与账户身份的对应关系，不执行脚本，也不跟随配置中的外部路径。
func thunderbirdAddresses(profile string) map[string]string {
	result := make(map[string]string)
	f, err := os.OpenInRoot(profile, "prefs.js")
	if err != nil {
		return result
	}
	defer f.Close()
	prefs := make(map[string]string)
	scanner := bufio.NewScanner(io.LimitReader(f, 8<<20))
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		args, ok := strings.CutPrefix(line, "user_pref(\"mail.")
		if !ok {
			continue
		}
		key, literal, ok := strings.Cut(args, "\",")
		if !ok || !strings.HasSuffix(literal, ");") {
			continue
		}
		switch key[strings.LastIndex(key, ".")+1:] {
		case "server", "identities", "useremail", "userName", "directory-rel", "directory", "hostname":
			if value, err := strconv.Unquote(strings.TrimSpace(strings.TrimSuffix(literal, ");"))); err == nil {
				prefs[key] = value
			}
		}
	}
	if scanner.Err() != nil {
		return result
	}
	owners := make(map[string][]string)
	for key, server := range prefs {
		if !strings.HasPrefix(key, "account.") || !strings.HasSuffix(key, ".server") {
			continue
		}
		ids := prefs[strings.TrimSuffix(key, ".server")+".identities"]
		for _, id := range strings.Split(ids, ",") {
			address := prefs["identity."+strings.TrimSpace(id)+".useremail"]
			owners[server] = append(owners[server], address)
		}
	}
	for key, value := range prefs {
		if !strings.HasPrefix(key, "server.") {
			continue
		}
		prefix, field, ok := strings.Cut(strings.TrimPrefix(key, "server."), ".")
		if !ok {
			continue
		}
		base := "server." + prefix + "."
		var path string
		switch field {
		case "directory-rel":
			rel, ok := strings.CutPrefix(value, "[ProfD]")
			if !ok || !filepath.IsLocal(rel) {
				continue
			}
			path = filepath.Join(profile, filepath.FromSlash(rel))
		case "directory":
			if prefs[base+"directory-rel"] != "" || !filepath.IsAbs(value) {
				continue
			}
			path = filepath.Clean(value)
		case "hostname":
			if prefs[base+"directory"] != "" || prefs[base+"directory-rel"] != "" || filepath.Base(value) != value {
				continue
			}
			for _, folder := range []string{"Mail", "ImapMail"} {
				addServer(result, filepath.Join(profile, folder, value), prefs[base+"userName"], owners[prefix])
			}
			continue
		default:
			continue
		}
		addServer(result, path, prefs[base+"userName"], owners[prefix])
	}
	return result
}

func addServer(result map[string]string, path, login string, identities []string) {
	email := addressFromName(login)
	if email == "" {
		for _, raw := range identities {
			value := addressFromName(raw)
			if value == "" {
				continue
			}
			if email != "" && email != value {
				email = ""
				break
			}
			email = value
		}
	}
	key := pathKey(path)
	if old, exists := result[key]; exists && old != email {
		email = ""
	}
	result[key] = email
}
