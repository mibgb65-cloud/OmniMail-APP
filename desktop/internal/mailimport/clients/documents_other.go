//go:build !windows

package clients

import "strings"

func platformRoots() []Root { return nil }

func isFixedPath(path string) bool { return !strings.HasPrefix(path, "//") }
