import assert from "node:assert/strict";
import test from "node:test";
import {
  sanitizeComposeHtml,
  sanitizeSignatureHtml,
} from "../src/components/compose/composeRichHtml.ts";
import {
  buildComposeSignatureBlock,
  hasComposeSignatureBlock,
  syncDraftSignatureForAccount,
  toggleDraftSignature,
} from "../src/components/compose/composeSignature.ts";

test("签名清洗：保留表格布局、安全内联样式与 https 外链图片，剥离 XSS", () => {
  const raw = [
    '<table cellpadding="0" cellspacing="0" border="0" style="color: #0f172a; position: fixed; background: url(https://evil.test/x.png)">',
    '<tr><td width="56" style="padding-right: 12px; border-right: 2px solid #2563eb">',
    '<img src="https://example.com/logo.png" width="48" height="48" alt="Logo" onerror="alert(1)" />',
    '</td><td><strong style="font-size: 14px; color: #1e293b">张三</strong><br/>',
    '<a href="https://omnimail.app" onclick="steal()">omnimail.app</a>',
    "<script>alert(1)</script></td></tr></table>",
  ].join("");

  const clean = sanitizeSignatureHtml(raw);
  assert.ok(clean.includes("<table "));
  assert.ok(clean.includes('cellpadding="0" cellspacing="0" border="0"'));
  assert.ok(clean.includes("color: #0f172a"));
  assert.ok(clean.includes("border-right: 2px solid #2563eb"));
  assert.ok(clean.includes('src="https://example.com/logo.png"'));
  assert.ok(clean.includes('href="https://omnimail.app"'));
  assert.ok(!clean.includes("position: fixed"));
  assert.ok(!clean.includes("evil.test"));
  assert.ok(!clean.includes("<script"));
  assert.ok(!clean.includes("onerror"));
  assert.ok(!clean.includes("onclick"));
});

test("正文清洗：仅在签名块内放行 https 图片，正文普通外链图仍拦截", () => {
  const html = [
    '<div>正文<img src="https://tracker.evil.com/pixel.gif" /></div>',
    '<div data-omnimail-signature="1" data-account-id="acc-1">',
    '<div>-- </div><table><tr><td><img src="https://example.com/logo.png" alt="Logo" /></td></tr></table>',
    "</div>",
  ].join("");

  const clean = sanitizeComposeHtml(html);
  assert.ok(!clean.includes("tracker.evil.com"));
  assert.ok(clean.includes('data-omnimail-signature="1"'));
  assert.ok(clean.includes('data-account-id="acc-1"'));
  assert.ok(clean.includes('src="https://example.com/logo.png"'));
});

test("切换发件账号自动替换签名块，切到无签名账号时移除签名块", () => {
  const accA = {
    id: "acc-a",
    signature: "Alice",
    signatureHtml: '<p><strong style="color:#2563eb">Alice</strong></p>',
  };
  const accB = {
    id: "acc-b",
    signature: "Bob · Team",
    signatureHtml: "<table><tr><td><b>Bob · Team</b></td></tr></table>",
  };
  const accEmpty = { id: "acc-c", signature: "", signatureHtml: "" };

  const initialHtml = `<div>你好</div><div><br /></div>${buildComposeSignatureBlock(accA)}`;
  const switched = syncDraftSignatureForAccount("你好", initialHtml, accB);
  assert.equal(switched.changed, true);
  assert.ok(switched.bodyHtml.includes('data-account-id="acc-b"'));
  assert.ok(switched.bodyHtml.includes("Bob · Team"));
  assert.ok(!switched.bodyHtml.includes("Alice"));
  assert.ok(switched.body.includes("你好"));
  assert.ok(switched.body.includes("Bob · Team"));

  const cleared = syncDraftSignatureForAccount(
    switched.body,
    switched.bodyHtml,
    accEmpty,
  );
  assert.equal(cleared.changed, true);
  assert.equal(hasComposeSignatureBlock(cleared.bodyHtml), false);
  assert.equal(cleared.body, "你好");
});

test("工具栏手动一键插入与移除签名", () => {
  const acc = {
    id: "acc-1",
    signature: "Omni Team",
    signatureHtml: "<p><em>Omni Team</em></p>",
  };

  const inserted = toggleDraftSignature("正文内容", "<div>正文内容</div>", acc);
  assert.equal(inserted.action, "inserted");
  assert.equal(hasComposeSignatureBlock(inserted.bodyHtml), true);
  assert.ok(inserted.bodyHtml.includes("<em>Omni Team</em>"));

  const removed = toggleDraftSignature(inserted.body, inserted.bodyHtml, acc);
  assert.equal(removed.action, "removed");
  assert.equal(hasComposeSignatureBlock(removed.bodyHtml), false);
  assert.equal(removed.body, "正文内容");
});
