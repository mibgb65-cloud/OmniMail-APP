import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { enUS } from "../src/i18n/enUS.ts";
import { zhCN } from "../src/i18n/zhCN.ts";

const rootDir = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);

test("首次配置页已移除冗余工程路径条、营销卡片及与安装向导重复的选项", () => {
  const screenSrc = readFileSync(
    path.join(rootDir, "src/components/onboarding/OnboardingScreen.tsx"),
    "utf8",
  );
  const pickerSrc = readFileSync(
    path.join(
      rootDir,
      "src/components/onboarding/OnboardingAppearancePicker.tsx",
    ),
    "utf8",
  );
  assert.equal(
    existsSync(
      path.join(rootDir, "src/components/onboarding/OnboardingHero.tsx"),
    ),
    false,
  );
  assert.equal(
    existsSync(
      path.join(rootDir, "src/components/onboarding/OnboardingInitCard.tsx"),
    ),
    false,
  );
  const combined = `${screenSrc}\n${pickerSrc}`;
  for (const legacyToken of [
    "pickDirectory",
    "changeDirBtn",
    "closeToTrayLabel",
    "launchAtStartupLabel",
    "onboarding-ready-strip",
    "installReadyTitle",
    "versionEncryptedBadge",
    "heroFeat1Title",
  ]) {
    assert.equal(
      combined.includes(legacyToken),
      false,
      `首次配置页不应再包含冗余标识 ${legacyToken}`,
    );
  }
  assert.match(pickerSrc, /role="radiogroup"/);
  assert.match(pickerSrc, /ob-theme-grid/);
  assert.match(pickerSrc, /ob-lang-segment/);
});

test("首次配置依次包含协议、邮箱、本机导入和 AI", () => {
  const screenSrc = readFileSync(
    path.join(rootDir, "src/components/onboarding/OnboardingScreen.tsx"),
    "utf8",
  );
  assert.match(screenSrc, /completeInitialSetup\(dataDir\)/);
  assert.match(screenSrc, /role="alert"/);
  assert.match(screenSrc, /\[role="checkbox"\][\s\S]*?focus\(\)/);
  const mailStep = readFileSync(
    path.join(rootDir, "src/components/onboarding/setup/MailStep.tsx"),
    "utf8",
  );
  assert.match(screenSrc, /<SetupProgress/);
  assert.match(mailStep, /type: "add-account"/);
  assert.match(mailStep, /<ManualImapInputs/);
  assert.match(screenSrc, /<MailStep[\s\S]*?<ImportStep[\s\S]*?<AiStep/);
  assert.match(screenSrc, /setScreen\("mail"\)/);
  assert.match(screenSrc, /onAgree:/);
  const modalSrc = readFileSync(
    path.join(rootDir, "src/components/onboarding/LegalDocModal.tsx"),
    "utf8",
  );
  assert.match(modalSrc, /legalAgreeBtn/);
  assert.match(modalSrc, /legalCloseBtn/);
});

test("中英文 onboarding 首次配置词条完全对称且无空值", () => {
  const zhKeys = Object.keys(zhCN.onboarding).sort();
  const enKeys = Object.keys(enUS.onboarding).sort();
  assert.deepEqual(enKeys, zhKeys);

  for (const requiredKey of [
    "setupHeading",
    "setupSubtitle",
    "appearanceLabel",
    "themeLight",
    "themeDark",
    "themeSystem",
    "languageLabel",
    "agreeLegalAria",
    "legalAndConj",
    "agreeLegalRequiredToast",
    "addFirstMailboxBtn",
    "manualImapDirectBtn",
    "skipForNowBtn",
    "welcome",
    "mailStep",
    "aiStep",
    "local",
    "domestic",
    "global",
    "aiEnable",
  ]) {
    assert.ok(zhCN.onboarding[requiredKey]?.length > 0, `zh.${requiredKey}`);
    assert.ok(enUS.onboarding[requiredKey]?.length > 0, `en.${requiredKey}`);
  }
});
