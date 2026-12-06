import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { parseMailtoUrl } from "../src/state/mailtoParser.ts";

const here = path.dirname(fileURLToPath(import.meta.url));
const frontendDir = path.resolve(here, "..");
const desktopDir = path.resolve(frontendDir, "..");

function readDesktop(rel) {
  return readFileSync(path.join(desktopDir, rel), "utf8");
}

test("macOS 平台运行时监听 Apple Event URL 与文件打开事件并唤醒窗口", () => {
  const darwinGo = readDesktop("platform_darwin.go");
  assert.match(darwinGo, /events\.Common\.ApplicationLaunchedWithUrl/);
  assert.match(darwinGo, /events\.Common\.ApplicationOpenedWithFile/);
  assert.match(
    darwinGo,
    /svc\.handleExternalOpenArg\(app,\s*event\.Context\(\)\.URL\(\)\)/,
  );
  assert.match(darwinGo, /svc\.handleExternalOpenArg\(app,\s*file\)/);

  const plist = readDesktop(path.join("build", "darwin", "Info.plist.tmpl"));
  assert.match(plist, /<string>mailto<\/string>/);
  assert.match(plist, /<string>omnimail<\/string>/);
});

test("启动意图仅通过单一 DesktopIntent 通道转发，避免重复建草稿", () => {
  const trayGo = readDesktop("tray_and_instance.go");
  assert.match(trayGo, /Type:\s*"compose-mailto"/);
  assert.match(trayGo, /Type:\s*"open-eml"/);
  assert.ok(!trayGo.includes('"app:open-mailto"'));
  assert.ok(!trayGo.includes('"app:open-file"'));

  const actionsTs = readDesktop(
    path.join("frontend", "src", "state", "desktopActions.ts"),
  );
  assert.ok(!actionsTs.includes('"app:open-mailto"'));
  assert.ok(!actionsTs.includes('"app:open-file"'));
});

test("parseMailtoUrl 遵循 RFC 6068：保留字面量加号、合并多收件人、兼容大小写与孤立百分号", () => {
  const parsed = parseMailtoUrl(
    'mailto:"Support, Team"%20<support+vip@suyoua.com>?to=hi@suyoua.com&CC=cc@suyoua.com&BCC=bcc@suyoua.com&Subject=C++%20Question?&Body=Line1%0D%0A100%%20满意?&Body=Line2#contact',
  );
  assert.deepEqual(parsed, {
    to: ['"Support, Team" <support+vip@suyoua.com>', "hi@suyoua.com"],
    cc: ["cc@suyoua.com"],
    bcc: ["bcc@suyoua.com"],
    subject: "C++ Question?",
    body: "Line1\n100% 满意?\nLine2",
  });
});
