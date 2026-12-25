import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import {
  computeUpdatePopoverLayout,
  extractReleaseHighlights,
  formatBuildTimestamp,
  formatByteSize,
  formatSpeedBps,
  resolveBuildChannel,
  resolveTopBarUpdateTier,
} from "../src/utils/updateFormat.ts";

const rootDir = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);

test("resolveTopBarUpdateTier 覆盖宽屏、笔记本、紧凑与 <860px 极窄四级自适应", () => {
  assert.equal(resolveTopBarUpdateTier(1600), "wide");
  assert.equal(resolveTopBarUpdateTier(1440), "wide");
  assert.equal(resolveTopBarUpdateTier(1280), "laptop");
  assert.equal(resolveTopBarUpdateTier(1025), "laptop");
  assert.equal(resolveTopBarUpdateTier(1024), "compact");
  assert.equal(resolveTopBarUpdateTier(860), "compact");
  assert.equal(resolveTopBarUpdateTier(859), "ultra");
});

test("computeUpdatePopoverLayout 严格钳位视口左右 >= 12px 且保证 960x640 下日志限高", () => {
  const wideLayout = computeUpdatePopoverLayout(
    { top: 10, bottom: 42, left: 1100, right: 1200 },
    1280,
    720,
    false,
  );
  assert.equal(wideLayout.width, 396);
  assert.equal(wideLayout.left, 1200 - 396);
  assert.equal(wideLayout.notesMaxHeight, 220);

  const minWinLayout = computeUpdatePopoverLayout(
    { top: 10, bottom: 42, left: 20, right: 52 },
    960,
    640,
    true,
  );
  assert.equal(minWinLayout.width, 356);
  assert.equal(minWinLayout.left, 12);
  assert.ok(
    minWinLayout.notesMaxHeight <= 340 && minWinLayout.notesMaxHeight <= 220,
  );
});

test("extractReleaseHighlights 提取前 3~5 条干净要点并格式化速度与文件大小", () => {
  const md = `
## v0.0.1.beta.18 更新说明
- **静默自动更新**：支持后台下载、SHA-256 校验与 NSIS 静默重启
- 重构「设置 → 关于 OmniMail」三卡片布局
1. 新增顶栏四档自适应更新胶囊与紧凑悬浮卡
* 清理早期运行态横幅预览卡片
- [查看仓库详情](https://github.com/mibgb65-cloud/OmniMail-APP)
- 第六条冗余说明不应超限
`;
  const list = extractReleaseHighlights(md, 5);
  assert.equal(list.length, 5);
  assert.equal(
    list[0],
    "静默自动更新：支持后台下载、SHA-256 校验与 NSIS 静默重启",
  );
  assert.equal(list[4], "查看仓库详情");

  assert.equal(formatByteSize(7_586_923), "7.2 MB");
  assert.equal(formatSpeedBps(4.2 * 1024 * 1024), "4.2 MB/s");
});

test("关于页与设置弹窗已移除运行态横幅预览卡片并接入真实版本号", () => {
  const aboutSrc = readFileSync(
    path.join(rootDir, "src/components/settings/ShortcutsAndAboutTabs.tsx"),
    "utf8",
  );
  const settingsSrc = readFileSync(
    path.join(rootDir, "src/components/settings/SettingsModal.tsx"),
    "utf8",
  );
  const settingsNavSrc = readFileSync(
    path.join(rootDir, "src/components/settings/SettingsSidebarNav.tsx"),
    "utf8",
  );
  assert.doesNotMatch(
    aboutSrc,
    /bannerOptions|aboutBannerPreviewTitle|switchedBannerMode/,
  );
  assert.doesNotMatch(settingsSrc, /"0\.1\.0"/);
  assert.doesNotMatch(settingsNavSrc, /"0\.1\.0"/);
  assert.match(settingsNavSrc, /updateStore\.buildInfo\.version/);

  const updaterApiSrc = readFileSync(
    path.join(rootDir, "src/services/updaterApi.ts"),
    "utf8",
  );
  assert.match(updaterApiSrc, /mibgb65-cloud\/OmniMail-APP\/releases/);
  assert.doesNotMatch(updaterApiSrc, /omnimail-org\/omnimail/);
});

test("resolveBuildChannel 精确归类 alpha / beta / stable 三轨构建通道", () => {
  assert.equal(resolveBuildChannel("alpha", "v0.0.2-alpha.1"), "alpha");
  assert.equal(resolveBuildChannel("", "v0.0.2-alpha.1"), "alpha");
  assert.equal(resolveBuildChannel("", "v0.0.2.alpha.3"), "alpha");
  assert.equal(resolveBuildChannel("beta", "v0.0.2-beta.1"), "beta");
  assert.equal(resolveBuildChannel("stable", "v0.0.2"), "stable");
});

test("formatBuildTimestamp 本地化 ISO 构建时间且对 dev 返回空串", () => {
  const formatted = formatBuildTimestamp("2026-11-27T12:09:02Z");
  assert.match(formatted, /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$/);
  assert.doesNotMatch(formatted, /[TZ]/);
  assert.equal(formatBuildTimestamp("dev"), "");
  assert.equal(formatBuildTimestamp(""), "");
  assert.equal(formatBuildTimestamp("custom-build"), "custom-build");
});

test("关于页以纯文字标题展示产品名，保留三轨 Alpha 徽章与双语词条", () => {
  const cardSrc = readFileSync(
    path.join(rootDir, "src/components/settings/AboutVersionCard.tsx"),
    "utf8",
  );
  const zhSrc = readFileSync(
    path.join(rootDir, "src/i18n/zh/settingsAdvanced.ts"),
    "utf8",
  );
  const enSrc = readFileSync(
    path.join(rootDir, "src/i18n/en/settingsAdvanced.ts"),
    "utf8",
  );
  assert.doesNotMatch(cardSrc, /<(BrandLogo|Icon)\b/);
  assert.match(cardSrc, /<h3\b[^>]*>\s*OmniMail Desktop\s*<\/h3>/);
  assert.match(cardSrc, /aboutAlphaBadge/);
  assert.match(zhSrc, /aboutAlphaBadge:\s*"Alpha 预览版"/);
  assert.match(enSrc, /aboutAlphaBadge:\s*"Alpha"/);
});
