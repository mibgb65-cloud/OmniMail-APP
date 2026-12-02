//go:build linux

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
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
	if dark, ok := probePortalColorScheme(); ok {
		return dark
	}
	if gtkTheme := strings.ToLower(strings.TrimSpace(os.Getenv("GTK_THEME"))); strings.Contains(gtkTheme, "dark") {
		return true
	}
	gsettings, err := exec.LookPath("gsettings")
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, gsettings, "get", "org.gnome.desktop.interface", "color-scheme").Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), "dark")
}

func probePortalColorScheme() (bool, bool) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false, false
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	call := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").
		CallWithContext(ctx, "org.freedesktop.portal.Settings.Read", 0, "org.freedesktop.appearance", "color-scheme")
	if call.Err != nil {
		return false, false
	}
	var outer dbus.Variant
	if err := call.Store(&outer); err != nil {
		return false, false
	}
	if inner, ok := outer.Value().(dbus.Variant); ok {
		if scheme, ok := inner.Value().(uint32); ok {
			return scheme == 1, true
		}
	}
	if scheme, ok := outer.Value().(uint32); ok {
		return scheme == 1, true
	}
	return false, false
}

func syncDataDirRegistryHint(_ string) {}
