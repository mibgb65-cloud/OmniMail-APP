import assert from "node:assert/strict";
import test from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createServer } from "vite";
import { t } from "../src/i18n/index.ts";
import {
  progressNote,
  retryLabel,
} from "../src/components/mail/translation/bannerProgress.ts";
import { readBatch } from "../src/components/mail/translation/translationProgress.ts";

test("TranslationBanner 按条而非按批显示进度、停止原因和续翻按钮", () => {
  const pair = "英语 → 简体中文";
  assert.equal(
    progressNote(t, "pending", pair, 18, 42),
    `${pair} · 已译 18 / 42 条（43%）`,
  );
  assert.equal(progressNote(t, "pending", pair, 0, 0), "准备翻译段落…");
  assert.equal(
    progressNote(t, "partial", pair, 24, 42),
    "已暂停，已保存 24 / 42 条",
  );
  assert.equal(
    progressNote(t, "partial", pair, 24, 42, "超时"),
    "已保存 24 / 42 条 · 第 25 条翻译失败（超时）",
  );
  assert.equal(retryLabel(t, true, 24), "从第 25 条继续");
  assert.equal(
    progressNote(t, "failed", pair, 0, 42, "超时"),
    "0 / 42 条完成 · 超时",
  );
  assert.equal(progressNote(t, "complete", pair, 42, 42), `${pair} · 共 42 条`);
});

test("读入 0 / N 首帧，拒绝超界计数和过期请求", () => {
  const key = { profileId: "profile", mailId: "mail", requestId: "request" };
  const first = {
    ...key,
    totalBatches: 7,
    completedBatches: 0,
    totalSegments: 42,
    completedSegments: 0,
    segments: {},
  };
  assert.equal(readBatch(key, first).totalSegments, 42);
  for (const patch of [
    { completedSegments: 43 },
    { completedSegments: 1.5 },
    { requestId: "other" },
    { segments: ["bad"] },
  ]) {
    assert.equal(readBatch(key, { ...first, ...patch }), undefined);
  }
});

test("实际横幅在断点与完整缓存状态提供各自的操作", async () => {
  const server = await createServer({
    configFile: false,
    appType: "custom",
    server: { middlewareMode: true, watch: null, hmr: false },
  });
  try {
    const { TranslationBannerView } = await server.ssrLoadModule(
      "/src/components/mail/translation/TranslationBannerView.tsx",
    );
    const props = {
      result: { content: { source: "en", target: "zh-CN", segments: {} } },
      hasTranslation: true,
      completedSegments: 24,
      totalSegments: 42,
      cached: true,
      mode: "original",
    };
    const partial = renderToStaticMarkup(
      createElement(TranslationBannerView, {
        ...props,
        partial: true,
        failed: true,
      }),
    );
    assert.match(partial, /<button[^>]*>从第 25 条继续<\/button>/);
    assert.match(partial, /aria-pressed="true">原文/);
    const complete = renderToStaticMarkup(
      createElement(TranslationBannerView, { ...props, completedSegments: 42 }),
    );
    assert.match(complete, /本地已缓存/);
    assert.match(complete, /<button[^>]*>重新翻译<\/button>/);
    assert.doesNotMatch(complete, /data-flash="true"/);
  } finally {
    await server.close();
  }
});
