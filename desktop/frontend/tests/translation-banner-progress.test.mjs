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

test("TranslationBanner 按条显示进度，并区分中途中断与单条跳过保留原文", () => {
  const pair = "英语 → 简体中文";
  assert.equal(
    progressNote(t, "pending", pair, 18, 42),
    `${pair} · 已译 18 / 42 段（43%）`,
  );
  assert.equal(progressNote(t, "pending", pair, 0, 0), "准备翻译段落…");
  assert.equal(
    progressNote(t, "partial", pair, 24, 42),
    "已暂停，已保存 24 / 42 段",
  );
  assert.equal(
    progressNote(t, "partial", pair, 24, 42, "超时"),
    "已保存 24 / 42 段 · 第 25 段翻译失败（超时）",
  );
  assert.equal(retryLabel(t, true, 24, 42, 0), "从第 25 段继续");
  assert.equal(
    progressNote(t, "partial", pair, 179, 180, "内容触发过滤", 1),
    "已译 179 / 180 段 · 1 段保留原文（内容触发过滤）",
  );
  assert.equal(
    progressNote(t, "partial", pair, 179, 180, undefined, 1),
    "已译 179 / 180 段 · 1 段保留原文",
  );
  assert.equal(retryLabel(t, true, 179, 180, 1), "重试失败段落");
  assert.equal(
    progressNote(t, "failed", pair, 0, 42, "超时"),
    "0 / 42 段完成 · 超时",
  );
  assert.equal(progressNote(t, "complete", pair, 42, 42), `${pair} · 共 42 段`);
});

test("读入首帧、长段译文与 failedSegments，拒绝超界计数和过期请求", () => {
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
  const longKey = "A".repeat(15000);
  const longVal = "译".repeat(15000);
  const longBatch = readBatch(key, {
    ...key,
    totalBatches: 100,
    completedBatches: 99,
    totalSegments: 600,
    completedSegments: 599,
    failedSegments: 1,
    segments: { [longKey]: longVal },
  });
  assert.equal(longBatch?.failedSegments, 1);
  assert.equal(longBatch?.segments[longKey], longVal);
  for (const patch of [
    { completedSegments: 43 },
    { completedSegments: 1.5 },
    { failedSegments: 43 },
    { failedSegments: -1 },
    { totalSegments: 801 },
    { requestId: "other" },
    { segments: ["bad"] },
  ]) {
    assert.equal(readBatch(key, { ...first, ...patch }), undefined);
  }
});

test("实际横幅在断点、单条跳过与完整缓存状态提供各自的操作", async () => {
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
    assert.match(partial, /<button[^>]*>从第 25 段继续<\/button>/);
    assert.match(partial, /aria-pressed="true">原文/);
    const skipped = renderToStaticMarkup(
      createElement(TranslationBannerView, {
        ...props,
        completedSegments: 179,
        totalSegments: 180,
        failedSegments: 1,
        partial: true,
        failed: true,
        error: "内容受限",
      }),
    );
    assert.match(skipped, /已译 179 \/ 180 段 · 1 段保留原文（内容受限）/);
    assert.match(skipped, /<button[^>]*>重试失败段落<\/button>/);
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
