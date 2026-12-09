import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const desktopDir = path.resolve(here, "..", "..");

function readDesktop(relPath) {
  return readFileSync(path.join(desktopDir, relPath), "utf8");
}

function readPngHeader(relPath) {
  const buf = readFileSync(path.join(desktopDir, relPath));
  assert.equal(
    buf.subarray(1, 4).toString("ascii"),
    "PNG",
    `${relPath} 必须是 PNG`,
  );
  return {
    width: buf.readUInt32BE(16),
    height: buf.readUInt32BE(20),
    colorType: buf.readUInt8(25),
  };
}

test("macOS 与 Windows 深色品牌图标具备正确的尺寸与 RGBA 透明通道", () => {
  const macDark = readPngHeader(
    path.join("build", "darwin", "appicon-dark.png"),
  );
  assert.equal(macDark.width, 1024);
  assert.equal(macDark.height, 1024);
  assert.equal(
    macDark.colorType,
    6,
    "macOS 深色 Dock 图标必须保留 RGBA 透明留白",
  );

  const winDark = readPngHeader(path.join("build", "appicon-dark.png"));
  assert.equal(winDark.width, 512);
  assert.equal(winDark.height, 512);
  assert.equal(winDark.colorType, 6, "Windows 深色图标必须使用 RGBA 通道");

  const darwinGo = readDesktop("app_icon_darwin.go");
  assert.match(darwinGo, /\/\/go:embed build\/darwin\/appicon-dark\.png/);
  assert.match(darwinGo, /func appIconForTheme\(dark bool\) \[\]byte/);

  const trayGo = readDesktop("tray_and_instance.go");
  assert.match(trayGo, /\/\/go:embed build\/appicon-dark\.png/);
});

test("macOS Dock 未读角标与外观切换接线完整", () => {
  const badgeState = readDesktop("native_badge_state.go");
  assert.match(badgeState, /func formatMacDockBadge\(unread int\) string/);
  assert.match(
    badgeState,
    /func formatWindowsTaskbarBadge\(unread int\) string/,
  );
  assert.match(badgeState, /return "99\+"/);

  const platformDarwin = readDesktop("platform_darwin.go");
  assert.match(platformDarwin, /dock\.New\(\)/);
  assert.match(platformDarwin, /macDockService\.RemoveBadge\(\)/);
  assert.match(platformDarwin, /macDockService\.SetBadge\(label\)/);
  assert.match(platformDarwin, /events\.Mac\.ApplicationDidChangeTheme/);
  assert.match(
    platformDarwin,
    /events\.Mac\.ApplicationDidChangeEffectiveAppearance/,
  );
  assert.match(platformDarwin, /app\.SetIcon\(icon\)/);
});

test("Windows 任务栏覆盖角标、窗口图标与托盘深浅色接线完整", () => {
  const platformWin = readDesktop("platform_windows.go");
  assert.match(platformWin, /events\.Windows\.SystemThemeChanged/);
  assert.match(platformWin, /w32\.NewTaskbarList3\(\)/);
  assert.match(platformWin, /tb\.SetOverlayIcon\(hwnd,\s*0,\s*nil\)/);
  assert.match(platformWin, /tb\.SetOverlayIcon\(hwnd,\s*hicon,\s*desc\)/);
  assert.match(platformWin, /w32\.WM_SETICON/);
  assert.match(platformWin, /tray\.SetDarkModeIcon\(dark\)/);
});

test("统一未读协调器覆盖 MailDelta、空间切换、账号变更与锁屏清零", () => {
  const shellRuntime = readDesktop("native_shell_runtime.go");
  assert.match(shellRuntime, /OnSessionClosing\([\s\S]*?c\.ApplyUnread\(0\)/);
  assert.match(shellRuntime, /case events\.MailDelta:/);
  assert.match(
    shellRuntime,
    /case events\.ProfileSwitched,\s*events\.AccountStatus:/,
  );

  const mainGo = readDesktop("main.go");
  assert.match(mainGo, /profMgr\.RegisterHook\(shell\)/);
  assert.match(mainGo, /shell\.AttachEvents\(bus,\s*syncMgr\)/);
  assert.match(mainGo, /setupPlatformRuntime\(app,\s*desktopSvc,\s*shell\)/);
});
