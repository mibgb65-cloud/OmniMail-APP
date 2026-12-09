package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ParseSHA256Sums 从 SHA256SUMS.txt 内容中解析指定资产名（或当前平台唯一安装包项）的 64 位十六进制摘要。
func ParseSHA256Sums(content string, assetName string) (string, error) {
	return ParseSHA256SumsForOS(content, assetName, runtime.GOOS)
}

// ParseSHA256SumsForOS 按指定平台从多行 SHA256SUMS.txt 中提取对应安装包校验值。
func ParseSHA256SumsForOS(content string, assetName string, goos string) (string, error) {
	target := strings.TrimSpace(assetName)
	if target != "" {
		if wantDesc, ok := isAllowedInstallerFileForOS(target, goos); !ok {
			return "", fmt.Errorf("目标安装包扩展名与当前平台 (%s) 不匹配", wantDesc)
		}
	}
	type entry struct {
		hash string
		file string
	}
	var entries []entry
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(strings.TrimPrefix(rawLine, "\uFEFF"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		h := strings.ToLower(strings.TrimSpace(fields[0]))
		if !isHexSHA256(h) {
			continue
		}
		rest := strings.TrimSpace(line[len(fields[0]):])
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "*"))
		fileBase := filepath.Base(strings.ReplaceAll(rest, "\\", "/"))
		entries = append(entries, entry{hash: h, file: fileBase})
	}
	for _, e := range entries {
		if target != "" && strings.EqualFold(e.file, target) {
			return e.hash, nil
		}
	}
	if target == "" {
		wantExt := expectedInstallerExt(goos)
		var matched []entry
		for _, e := range entries {
			if strings.HasSuffix(strings.ToLower(e.file), strings.ToLower(wantExt)) {
				matched = append(matched, e)
			}
		}
		if len(matched) == 1 {
			return matched[0].hash, nil
		}
		if resolveTargetOS(goos) == "linux" {
			archToken := "linux-" + resolveTargetArch("")
			for _, e := range matched {
				if strings.Contains(strings.ToLower(e.file), archToken) {
					return e.hash, nil
				}
			}
			for _, e := range entries {
				if _, ok := isAllowedInstallerFileForOS(e.file, "linux"); ok &&
					strings.Contains(strings.ToLower(e.file), archToken) {
					return e.hash, nil
				}
			}
		}
	}
	return "", errors.New("SHA256SUMS.txt 中未找到对应安装包的 SHA-256 校验值")
}

func isHexSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// ComputeFileSHA256 计算本地文件的 SHA-256 小写十六进制摘要。
func ComputeFileSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}
