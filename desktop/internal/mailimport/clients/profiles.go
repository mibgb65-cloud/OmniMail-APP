package clients

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Thunderbird 允许将配置放到默认 Profiles 之外。仅接纳有实际配置和邮件子目录的本地配置。
func profileRoots(roots []Root) []Root {
	var profiles []Root
	for _, root := range roots {
		if root.Client != thunderbird {
			continue
		}
		base := root.Path
		if filepath.Base(base) == "Profiles" {
			base = filepath.Dir(base)
		}
		for _, profile := range configuredProfiles(base) {
			profiles = append(profiles, Root{profile, thunderbird})
		}
	}
	return profiles
}

func configuredProfiles(base string) []string {
	f, err := os.OpenInRoot(base, "profiles.ini")
	if err != nil {
		return nil
	}
	defer f.Close()
	var found []string
	scanner := bufio.NewScanner(io.LimitReader(f, 512<<10))
	inProfile := false
	for scanner.Scan() && len(found) < 256 {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			inProfile = strings.HasPrefix(line, "[Profile")
			continue
		}
		if !inProfile {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(name), "Path") {
			continue
		}
		path := filepath.FromSlash(strings.TrimSpace(value))
		if filepath.IsLocal(path) {
			path = filepath.Join(base, path)
		}
		if !filepath.IsAbs(path) || !isFixedPath(path) || filepath.Dir(path) == path {
			continue
		}
		path = filepath.Clean(path)
		if info, err := os.Lstat(path); err != nil || !info.IsDir() {
			continue
		}
		info, err := os.Lstat(filepath.Join(path, "prefs.js"))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		for _, child := range []string{"Mail", "ImapMail"} {
			if info, err := os.Lstat(filepath.Join(path, child)); err == nil && info.IsDir() {
				found = append(found, path)
				break
			}
		}
	}
	return found
}
