import assert from "node:assert/strict";
import { test } from "node:test";
import {
  adaptShortcutKeys,
  detectClientPlatform,
  formatPlatformShortcut,
} from "./platform.ts";

test("detectClientPlatform 优先信任后端构建平台并在未知时回退 Navigator 特征", () => {
  assert.equal(detectClientPlatform("darwin"), "darwin");
  assert.equal(detectClientPlatform("windows"), "windows");
  assert.equal(detectClientPlatform("linux"), "other");
  assert.equal(
    detectClientPlatform("", {
      platform: "MacIntel",
      userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5)",
    }),
    "darwin",
  );
  assert.equal(
    detectClientPlatform("", {
      platform: "Win32",
      userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
    }),
    "windows",
  );
});

test("formatPlatformShortcut 在 macOS 与 Windows 下准确转换修饰键", () => {
  assert.equal(formatPlatformShortcut("Ctrl+K", true), "⌘K");
  assert.equal(formatPlatformShortcut("Ctrl K", true), "⌘K");
  assert.equal(formatPlatformShortcut("Ctrl+,", true), "⌘,");
  assert.equal(formatPlatformShortcut("Shift+Ctrl+A", true), "⇧⌘A");
  assert.equal(formatPlatformShortcut("Ctrl+Shift+T", true), "⇧⌘T");
  assert.equal(formatPlatformShortcut("Alt+A", true), "Option+A");
  assert.equal(formatPlatformShortcut("Ctrl+Enter", true), "⌘Enter");
  assert.equal(formatPlatformShortcut("Esc", true), "Esc");

  assert.equal(formatPlatformShortcut("Ctrl+K", false), "Ctrl+K");
  assert.equal(formatPlatformShortcut("Alt+A", false), "Alt+A");
});

test("adaptShortcutKeys 适配设置页快捷键帽数组", () => {
  assert.deepEqual(adaptShortcutKeys(["Ctrl", "K"], true), ["⌘", "K"]);
  assert.deepEqual(adaptShortcutKeys(["Ctrl", "Shift", "T"], true), [
    "⌘",
    "⇧",
    "T",
  ]);
  assert.deepEqual(adaptShortcutKeys(["Alt", "A"], true), ["Option", "A"]);
  assert.deepEqual(adaptShortcutKeys(["Ctrl", "K"], false), ["Ctrl", "K"]);
});
