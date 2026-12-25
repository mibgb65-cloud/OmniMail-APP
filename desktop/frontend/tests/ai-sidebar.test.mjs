import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import Markdown from "react-markdown";
import { aiMarkdownOptions } from "../src/components/ai/aiMarkdownOptions.ts";
import {
  aiWidthRange,
  clampAiWidth,
} from "../src/components/ai/aiPanelWidth.ts";
import { mailAiScope } from "../src/components/ai/aiPrivacyScope.ts";
import { normalizeSummaryDeadlines } from "../src/components/ai/autoMailSummary.ts";

test("AI 侧栏宽度被限制在工作区可用范围内", () => {
  assert.deepEqual(aiWidthRange(800), { min: 280, max: 640 });
  assert.deepEqual(aiWidthRange(366.9), { min: 280, max: 366 });
  assert.deepEqual(aiWidthRange(234), { min: 234, max: 234 });
  assert.equal(clampAiWidth(600, 280, 366), 366);
  assert.equal(clampAiWidth(600, 280, 640), 600);
  assert.equal(clampAiWidth(Number.NaN, 280, 640), 336);
});

test("AI Markdown 渲染排版，不创建远程图片、链接或原始 HTML", () => {
  const text = [
    "**重要**",
    "- 有序信息",
    "",
    "```txt\nhello\n```",
    "",
    "[示例](https://example.com)",
    "![附件预览](https://example.com/image.png)",
    "<div>原始 HTML</div>",
  ].join("\n");
  const html = renderToStaticMarkup(
    createElement(Markdown, aiMarkdownOptions, text),
  );
  assert.match(html, /<strong>重要<\/strong>/);
  assert.match(html, /<li>有序信息<\/li>/);
  assert.match(html, /<pre><code/);
  assert.match(html, /<span>示例<\/span>/);
  assert.match(html, /<span>附件预览<\/span>/);
  assert.doesNotMatch(html, /<img|href=|src=|原始 HTML/);
});

test("单封确认框按请求种类和工作空间字段生成范围", () => {
  const settings = {
    aiIncludeSenderName: true,
    aiIncludePriority: true,
    aiIncludeChatHistory: false,
  };
  const scope = mailAiScope(settings, "zh-CN", "chat");
  const personal = { ...settings, aiPersonalMemory: "先说结论" };
  assert.match(
    mailAiScope(personal, "zh-CN", "draft", "婉拒").mailContent,
    /本次回复方向、个性化记忆/,
  );
  assert.doesNotMatch(
    mailAiScope(personal, "zh-CN", "draft", " ").mailContent,
    /方向/,
  );
  assert.doesNotMatch(
    mailAiScope(personal, "zh-CN", "calendar").mailContent,
    /个性化记忆/,
  );
  assert.match(
    mailAiScope(personal, "zh-CN", "chat").mailContent,
    /个性化记忆/,
  );
  assert.equal(scope.mailContent, "邮件正文、邮件优先级、发件人姓名、本次提问");
  assert.match(scope.notShared, /问答记忆/);
  assert.match(scope.notShared, /附件/);
  assert.doesNotMatch(
    mailAiScope(settings, "zh-CN", "analysis").mailContent,
    /近期问答|本次提问/,
  );
  assert.match(
    mailAiScope(settings, "zh-CN", "calendar").mailContent,
    /收信时间和时区/,
  );
  assert.equal(
    mailAiScope({ aiIncludeSenderAndAttachments: true }, "zh-CN").short,
    "邮件正文、邮件主题",
  );
  assert.match(
    mailAiScope({ ...settings, aiIncludeChatHistory: true }, "en-US", "chat")
      .mailContent,
    /previous exchanges/,
  );
});

test("关键时间与待办支持自适应折行并过滤空白项，长文本不撑破卡片", () => {
  assert.deepEqual(
    normalizeSummaryDeadlines([
      { label: "  ", timeText: " ", urgent: true },
      {
        label: "  手动续订域名 snipxn.com ",
        timeText: " 2026年12月25日到期；邮件称约一个月后续订 ",
        urgent: true,
      },
      { label: "", timeText: "明天 12:00 前", urgent: false },
    ]),
    [
      {
        label: "手动续订域名 snipxn.com",
        timeText: "2026年12月25日到期；邮件称约一个月后续订",
        urgent: true,
      },
      { label: "", timeText: "明天 12:00 前", urgent: false },
    ],
  );

  const stylesDir = path.resolve(
    path.dirname(fileURLToPath(import.meta.url)),
    "../src/styles",
  );
  const draftCss = readFileSync(path.join(stylesDir, "ai-draft.css"), "utf8");
  assert.match(draftCss, /\.ai-summary-deadline\s*\{[^}]*flex-wrap:\s*wrap/s);
  assert.match(
    draftCss,
    /\.ai-deadline-time\s*\{[^}]*max-width:\s*100%[^}]*overflow-wrap:\s*anywhere/s,
  );
  assert.doesNotMatch(
    draftCss,
    /\.ai-deadline-time\s*\{[^}]*flex-shrink:\s*0/s,
  );
});
