//go:build darwin

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func queryVolumeSpace(targetPath string) (freeBytes uint64, totalBytes uint64) {
	probe := filepath.Clean(targetPath)
	if probe == "" || probe == "." {
		probe = "/"
	}
	for {
		if info, err := os.Stat(probe); err == nil && info.IsDir() {
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	var stat unix.Statfs_t
	if err := unix.Statfs(probe, &stat); err != nil || stat.Bsize <= 0 {
		const fallbackGib = 64 * 1024 * 1024 * 1024
		return fallbackGib, fallbackGib * 2
	}
	bsize := uint64(stat.Bsize)
	return stat.Bavail * bsize, stat.Blocks * bsize
}

func detectSystemDarkTheme() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), "dark")
}

func syncDataDirRegistryHint(_ string) {}
