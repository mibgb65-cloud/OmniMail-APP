import assert from "node:assert/strict";
import { test } from "node:test";
import { isLocalArchiveAccount } from "../src/types/account.ts";
import {
  computeMailImportPercent,
  IDLE_MAIL_IMPORT_STATE,
  isMailImportActive,
  isMailImportProgressPayload,
} from "../src/types/mailImport.ts";
import { resolveConciseProviderLabel } from "../src/utils/accountDisplay.ts";

test("isMailImportProgressPayload validates progress events", () => {
  assert.equal(isMailImportProgressPayload(null), false);
  assert.equal(
    isMailImportProgressPayload({ status: "bogus", importedCount: 0 }),
    false,
  );
  assert.equal(
    isMailImportProgressPayload({
      ...IDLE_MAIL_IMPORT_STATE,
      status: "running",
      importedCount: 42,
    }),
    true,
  );
  assert.equal(isMailImportActive("scanning"), true);
  assert.equal(isMailImportActive("running"), true);
  assert.equal(isMailImportActive("completed"), false);
});

test("computeMailImportPercent computes byte/file progress cleanly", () => {
  assert.equal(
    computeMailImportPercent({
      ...IDLE_MAIL_IMPORT_STATE,
      status: "running",
      totalBytes: 1000,
      processedBytes: 450,
    }),
    45,
  );
  assert.equal(
    computeMailImportPercent({
      ...IDLE_MAIL_IMPORT_STATE,
      status: "running",
      totalFiles: 10,
      processedFiles: 10,
    }),
    99,
  );
  assert.equal(
    computeMailImportPercent({
      ...IDLE_MAIL_IMPORT_STATE,
      status: "completed",
      totalFiles: 10,
      processedFiles: 10,
    }),
    100,
  );
});

test("local-archive account helper and concise provider label", () => {
  assert.equal(
    isLocalArchiveAccount({ provider: "local-archive", protocol: "local" }),
    true,
  );
  assert.equal(
    isLocalArchiveAccount({ provider: "qq", protocol: "imap" }),
    false,
  );
  assert.equal(
    resolveConciseProviderLabel("local-archive", "a@archive.local", "zh-CN"),
    "本地归档",
  );
  assert.equal(
    resolveConciseProviderLabel("local-archive", "a@archive.local", "en-US"),
    "Local Archive",
  );
});
