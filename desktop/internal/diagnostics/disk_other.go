//go:build !windows

package diagnostics

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func queryFreeDiskBytes(targetPath string) int64 {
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
		return 0
	}
	free := stat.Bavail * uint64(stat.Bsize)
	const maxInt64 = uint64(1<<63 - 1)
	if free > maxInt64 {
		return int64(maxInt64)
	}
	return int64(free)
}
