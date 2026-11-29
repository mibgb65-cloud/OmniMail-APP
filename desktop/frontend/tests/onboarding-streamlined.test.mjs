import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { enUS } from "../src/i18n/enUS.ts";
import { zhCN } from "../src/i18n/zhCN.ts";

const rootDir = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);

test("OnboardingInitCard 已彻底移除与 NSIS 重复的数据目录输入与托盘/自启勾选", () => {
  const initCardSrc = readFileSync(
    path.join(rootDir, "src/components/onboarding/OnboardingInitCard.tsx"),
    "utf8",
  );
  for (const legacyToken of [
    "pickDirectory",
    "changeDirBtn",
    "closeToTrayLabel",
    "launchAtStartupLabel",
    "onChangeDataDir",
  ]) {
    assert.equal(
      initCardSrc.includes(legacyToken),
      false,
      `OnboardingInitCard 不应再包含重复配置项标识 ${legacyToken}`,
    );
  }
  assert.match(initCardSrc, /onboarding-ready-strip/);
  assert.match(initCardSrc, /installReadyTitle/);
  assert.match(initCardSrc, /appearanceLangTitle/);
});

test("OnboardingScreen 与 OnboardingHero 动态读取 buildInfo.version 且合并单行法律条款", () => {
  const screenSrc = readFileSync(
    path.join(rootDir, "src/components/onboarding/OnboardingScreen.tsx"),
    "utf8",
  );
  const heroSrc = readFileSync(
    path.join(rootDir, "src/components/onboarding/OnboardingHero.tsx"),
    "utf8",
  );
  assert.doesNotMatch(screenSrc, /0\.1\.0/);
  assert.doesNotMatch(heroSrc, /OmniMail 0\.1\b|0\.1\.0/);
  assert.match(screenSrc, /updateStore\.buildInfo\.version/);
  assert.match(heroSrc, /updateStore\.buildInfo\.version/);
  assert.match(screenSrc, /onboarding-legal-attention/);
  assert.match(screenSrc, /agreeLegalRequiredToast/);
});

test("中英文 onboarding 精简欢迎首屏词条完全对称且保留 {version}/{dir} 占位符", () => {
  const zhKeys = Object.keys(zhCN.onboarding).sort();
  const enKeys = Object.keys(enUS.onboarding).sort();
  assert.deepEqual(enKeys, zhKeys);

  for (const requiredKey of [
    "installReadyTitle",
    "installReadyPath",
    "installReadyReadonlyBadge",
    "appearanceLangTitle",
    "appearanceLangHint",
    "agreeLegalAria",
    "legalAndConj",
    "agreeLegalRequiredToast",
  ]) {
    assert.ok(zhCN.onboarding[requiredKey]?.length > 0, `zh.${requiredKey}`);
    assert.ok(enUS.onboarding[requiredKey]?.length > 0, `en.${requiredKey}`);
  }

  assert.match(zhCN.onboarding.versionEncryptedBadge, /\{version\}/);
  assert.match(enUS.onboarding.versionEncryptedBadge, /\{version\}/);
  assert.match(zhCN.onboarding.heroPill, /\{version\}/);
  assert.match(enUS.onboarding.heroPill, /\{version\}/);
  assert.match(zhCN.onboarding.installReadyPath, /\{dir\}/);
  assert.match(enUS.onboarding.installReadyPath, /\{dir\}/);
});
