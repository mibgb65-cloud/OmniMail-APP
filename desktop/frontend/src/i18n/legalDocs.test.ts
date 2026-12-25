import assert from "node:assert/strict";
import { test } from "node:test";
import { LEGAL_DOCS } from "../data/legalDocsZh.ts";
import { LEGAL_DOCS_EN } from "./legalDocsEn.ts";

test("中英文法律协议均为 V1.1 且隐私政策包含双平台系统级加密与 Google Limited Use 声明", () => {
  assert.equal(LEGAL_DOCS.terms.badge, "正式版 · V1.1");
  assert.equal(LEGAL_DOCS.privacy.badge, "正式版 · V1.1");
  assert.equal(LEGAL_DOCS_EN.terms.badge, "Official · V1.1");
  assert.equal(LEGAL_DOCS_EN.privacy.badge, "Official · V1.1");

  assert.equal(LEGAL_DOCS.privacy.sections.length, 7);
  assert.equal(LEGAL_DOCS_EN.privacy.sections.length, 7);

  const zhVaultBody = LEGAL_DOCS.privacy.sections[1]?.body ?? "";
  assert.match(zhVaultBody, /Windows DPAPI/);
  assert.match(zhVaultBody, /macOS Keychain/);
  assert.match(zhVaultBody, /Secret Service/);

  const enVaultBody = LEGAL_DOCS_EN.privacy.sections[1]?.body ?? "";
  assert.match(enVaultBody, /Windows DPAPI/);
  assert.match(enVaultBody, /macOS Keychain/);
  assert.match(enVaultBody, /Secret Service/);

  const zhGoogleBody = LEGAL_DOCS.privacy.sections[6]?.body ?? "";
  assert.match(zhGoogleBody, /Google API Services User Data Policy/);
  assert.match(zhGoogleBody, /Limited Use/);
  assert.match(zhGoogleBody, /https:\/\/mail\.google\.com\//);

  const enGoogleBody = LEGAL_DOCS_EN.privacy.sections[6]?.body ?? "";
  assert.match(
    enGoogleBody,
    /OmniMail's use and transfer to any other app of information received from Google APIs will adhere to the Google API Services User Data Policy, including the Limited Use requirements\./,
  );
  assert.match(enGoogleBody, /https:\/\/mail\.google\.com\//);
  assert.match(enGoogleBody, /never used to train generalized AI\/ML models/);

  const zhTermsIntro = LEGAL_DOCS.terms.sections[0]?.body ?? "";
  const zhTermsWarranty = LEGAL_DOCS.terms.sections[5]?.body ?? "";
  assert.match(zhTermsIntro, /AGPL-3\.0-only/);
  assert.match(zhTermsWarranty, /AGPL-3\.0-only/);

  const enTermsIntro = LEGAL_DOCS_EN.terms.sections[0]?.body ?? "";
  const enTermsWarranty = LEGAL_DOCS_EN.terms.sections[5]?.body ?? "";
  assert.match(enTermsIntro, /AGPL-3\.0-only/);
  assert.match(enTermsWarranty, /AGPL-3\.0-only/);
});
