import assert from "node:assert/strict";
import { test } from "node:test";
import { isLocalArchiveAccount } from "../src/types/account.ts";
import { mapClientSources } from "../src/types/clientImport.ts";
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

test("按唯一的完整地址匹配，支持一个账户的多份数据和自动归档", () => {
  const accounts = [
    { id: "a", email: " A@example.test " },
    { id: "b", email: "b@example.test" },
  ];
  const sources = [
    "a@example.test",
    "A@example.test",
    "b@example.test",
    "a+tag@example.test",
    "",
  ].map((email, i) => ({ id: String(i), email, archiveId: "auto-" + i }));
  const all = mapClientSources(sources, accounts, {});
  assert.deepEqual(
    all.map((row) => row.accountId),
    ["a", "a", "b", "auto-3", "auto-4"],
  );
  assert.ok(all.every((row) => row.checked));
  assert.deepEqual(
    mapClientSources(sources, accounts, {}, "a").map((row) => row.checked),
    [true, true, false, false, false],
  );
  const dupe = mapClientSources(
    sources,
    [...accounts, { id: "a2", email: "a@example.test" }],
    {},
  );
  assert.equal(dupe[0].accountId, "auto-0");
  assert.equal(dupe[0].matched, false);
});

test("后续接入的邮箱可以自动匹配，手动调整和取消勾选优先，已删除的目标禁止写入", () => {
  const sources = [{ id: "s", email: "me@example.test", archiveId: "local" }];
  const accounts = [
    { id: "m", email: "me@example.test" },
    { id: "b", email: "b@example.test" },
  ];
  assert.equal(mapClientSources(sources, [], {})[0].accountId, "local");
  assert.equal(
    mapClientSources(sources, accounts, { s: { checked: false } })[0].accountId,
    "m",
  );
  const choices = { s: { checked: true, accountId: "b" } };
  assert.equal(mapClientSources(sources, accounts, choices)[0].accountId, "b");
  assert.equal(
    mapClientSources(sources, [accounts[0]], choices)[0].accountId,
    "",
  );
  assert.equal(
    mapClientSources(sources, accounts, { s: { checked: false } })[0].checked,
    false,
  );
});

test("屏蔽非法来源进度与无效空间标识", () => {
  const row = {
    name: "box",
    client: "Outlook",
    accountId: "a",
    imported: 2,
    skipped: 0,
    failed: 0,
    status: "running",
  };
  const event = { ...IDLE_MAIL_IMPORT_STATE, profileId: "p", sources: [row] };
  assert.equal(isMailImportProgressPayload(event), true);
  for (const patch of [
    { failed: -1 },
    { name: null },
    { skipped: NaN },
    { status: "other" },
    { accountId: 4 },
  ]) {
    assert.equal(
      isMailImportProgressPayload({
        ...event,
        sources: [{ ...row, ...patch }],
      }),
      false,
    );
  }
  assert.equal(isMailImportProgressPayload({ ...event, profileId: 8 }), false);
});
