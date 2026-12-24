import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import {
  deriveEffectiveTranslationEntry,
  revokeSoftTranslationEntry,
} from "../src/components/mail/translation/translationSensitiveSync.ts";
import {
  failTranslation,
  finishTranslation,
  startTranslation,
} from "../src/components/mail/translation/translationStreamState.ts";
import { parseBackendError } from "../src/services/errorParser.ts";
import {
  allowSensitiveOnceInState,
  createSensitiveGuardState,
  isMailBlockedForAi,
  recordSensitiveBlockInState,
  resolveMailSensitiveBlock,
  revokeSensitiveOverrideInState,
} from "../src/state/sensitiveGuardState.ts";

const rootDir = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);
const readSrc = (rel) => readFileSync(path.join(rootDir, rel), "utf8");

test("errorParser 保留 ERR_AI_SENSITIVE_SOFT_BLOCKED 与硬拦截的本地命中原因", () => {
  const rawSoft =
    "[ERR_AI_SENSITIVE_SOFT_BLOCKED] 正文检测到验证码标签及邻近独立验证码数字";
  const softZh = parseBackendError(new Error(rawSoft), "zh-CN");
  assert.equal(softZh.code, "ERR_AI_SENSITIVE_SOFT_BLOCKED");
  assert.equal(softZh.message, "邮件正文可能包含验证码");

  const softEn = parseBackendError(new Error(rawSoft), "en-US");
  assert.equal(softEn.code, "ERR_AI_SENSITIVE_SOFT_BLOCKED");
  assert.doesNotMatch(softEn.message, /[\u4e00-\u9fff]/);
  assert.match(softEn.message, /verification code/i);

  const hardEn = parseBackendError(
    new Error("[ERR_AI_SENSITIVE_BLOCKED] 检测到 PEM 私钥文本块，严禁外发"),
    "en-US",
  );
  assert.equal(hardEn.code, "ERR_AI_SENSITIVE_BLOCKED");
  assert.doesNotMatch(hardEn.message, /[\u4e00-\u9fff]/);
  assert.match(hardEn.message, /Private key content/i);
});

test("会话级敏感分级状态：软拦截可放行并随时撤销，硬拦截永不可放行", () => {
  const mail = { id: "mail-otp", folder: "inbox" };
  let state = createSensitiveGuardState();
  state = recordSensitiveBlockInState(
    state,
    mail.id,
    "soft",
    "主题命中一次性验证码/动态口令特征",
  );
  assert.equal(isMailBlockedForAi(mail, state), true);
  assert.equal(
    resolveMailSensitiveBlock(mail, state.sensitiveBlocks, "zh-CN")?.tier,
    "soft",
  );

  // 点击放行后解除阻断，正文工具区与翻译横幅共享 overriddenSensitiveIds
  state = allowSensitiveOnceInState(state, mail.id);
  assert.equal(state.overriddenSensitiveIds.has(mail.id), true);
  assert.equal(isMailBlockedForAi(mail, state), false);

  // 点击撤销后立即恢复软拦截态
  state = revokeSensitiveOverrideInState(state, mail.id);
  assert.equal(state.overriddenSensitiveIds.has(mail.id), false);
  assert.equal(isMailBlockedForAi(mail, state), true);

  // 硬拦截邮件即使调用 allowSensitiveOnceInState 也不可放行
  const hardMail = { id: "mail-pem", folder: "inbox" };
  state = recordSensitiveBlockInState(
    state,
    hardMail.id,
    "hard",
    "检测到 PEM 私钥文本块，严禁外发",
  );
  state = allowSensitiveOnceInState(state, hardMail.id);
  assert.equal(state.overriddenSensitiveIds.has(hardMail.id), false);
  assert.equal(isMailBlockedForAi(hardMail, state), true);

  const spamMail = { id: "mail-spam", folder: "spam" };
  assert.equal(isMailBlockedForAi(spamMail, state), true);
  assert.equal(
    resolveMailSensitiveBlock(spamMail, state.sensitiveBlocks, "en-US")?.tier,
    "hard",
  );
});

test("翻译条目保留错误码，撤销脱敏放行后立即还原原文视图", () => {
  const key = { profileId: "p1", mailId: "mail-otp", requestId: "req-1" };
  const opts = {
    source: "auto",
    target: "zh-CN",
    mode: "translated",
    includeSubject: true,
  };
  const started = startTranslation(key, opts, "bilibili");
  const failed = failTranslation(
    started,
    key,
    "主题命中一次性验证码/动态口令特征",
    "ERR_AI_SENSITIVE_SOFT_BLOCKED",
  );
  assert.equal(failed.errorCode, "ERR_AI_SENSITIVE_SOFT_BLOCKED");

  const finished = finishTranslation(started, {
    ...key,
    source: "en",
    subject: "登录验证码",
    segments: { "Your code is 482910": "您的验证码是 [REDACTED_CODE]" },
    completedBatches: 1,
    totalBatches: 1,
  });
  const revoked =
    deriveEffectiveTranslationEntry(
      finished,
      { tier: "soft", reason: "主题命中一次性验证码/动态口令特征" },
      false,
      "主题命中一次性验证码/动态口令特征",
    ) ?? revokeSoftTranslationEntry(finished, "");
  assert.equal(revoked.mode, "original");
  assert.equal(revoked.phase, "failed");
  assert.equal(revoked.errorCode, "ERR_AI_SENSITIVE_SOFT_BLOCKED");
  assert.deepEqual(revoked.result.content.segments, {});
  assert.equal(
    deriveEffectiveTranslationEntry(
      failed,
      { tier: "soft", reason: "主题命中一次性验证码/动态口令特征" },
      true,
      "主题命中一次性验证码/动态口令特征",
    ),
    undefined,
  );
});

test("ReaderAiResult、AiSensitiveGuardCard、TranslationBanner 与设计稿主题 Token 契约完整", () => {
  const guardCard = readSrc("src/components/ai/AiSensitiveGuardCard.tsx");
  const aiPane = readSrc("src/components/ai/reader/ReaderAiResult.tsx");
  const aiBadge = readSrc("src/components/ai/AiPrivacyBadge.tsx");
  const bannerView = readSrc(
    "src/components/mail/translation/TranslationBannerView.tsx",
  );
  const tokensCss = readSrc("src/styles/ai-sensitive-guard-tokens.css");
  const trGuardCss = readSrc("src/styles/mail-translation-guard.css");

  assert.match(guardCard, /ai\.softBlockTitle/);
  assert.match(guardCard, /ai\.softBlockAllowBtn/);
  assert.match(guardCard, /ai\.hardBlockTitle/);
  assert.match(guardCard, /ai\.hardBlockLockedHint/);
  assert.match(
    guardCard,
    /isHard \? \(\s*<div className="ai-sensitive-locked-bar"/s,
  );

  assert.match(aiPane, /AiSensitiveGuardCard/);
  assert.match(aiPane, /allowSensitiveOnce\(mail\.id\)/);
  assert.match(aiPane, /runAction\(mail\.id,\s*selection,\s*true,\s*true\)/);
  assert.match(aiBadge, /AiSensitiveOverrideBar/);
  assert.match(aiBadge, /revokeSensitiveOverride/);

  assert.match(bannerView, /ERR_AI_SENSITIVE_SOFT_BLOCKED/);
  assert.match(bannerView, /ERR_AI_SENSITIVE_BLOCKED/);
  assert.match(bannerView, /translation\.translateAnywayBtn/);
  assert.match(bannerView, /translation\.overriddenBadge/);
  assert.match(bannerView, /translation\.revokeOverrideBtn/);
  assert.match(
    bannerView,
    /failed && result && !isSoftBlocked && !isHardBlocked/,
  );

  const feedbackCss = readSrc("src/styles/tokens/feedback.css");
  for (const tok of [
    "--ai-guard-soft-bg: var(--status-warning-bg)",
    "--ai-guard-hard-bg: var(--status-danger-bg)",
    "--ai-guard-override-bg: var(--status-success-bg)",
  ]) {
    assert.ok(tokensCss.includes(tok), `缺少语义映射 ${tok}`);
  }
  assert.match(feedbackCss, /--status-warning-bg:/);
  assert.match(feedbackCss, /--status-danger-bg:/);
  assert.match(feedbackCss, /--status-success-bg:/);
  for (const css of [tokensCss, trGuardCss]) {
    assert.ok(css.includes("-soft-cta-bg: var(--brand-primary)"));
    assert.ok(css.includes("-soft-cta-hover: var(--action-hover)"));
    assert.ok(css.includes("-soft-cta-ink: var(--brand-primary-ink)"));
  }
  assert.ok(trGuardCss.toLowerCase().includes("#261d0f"));
  assert.ok(trGuardCss.toLowerCase().includes("#854d0e"));
});
