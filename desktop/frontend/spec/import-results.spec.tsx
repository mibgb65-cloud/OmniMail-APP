import { renderToStaticMarkup } from "react-dom/server";
import { expect, it, vi } from "vitest";
import { MailImportProgressSection } from "../src/components/overlays/mail-import/MailImportProgressSection";
import { importNotice } from "../src/state/mailImportResult";
import { mapSnapshot } from "../src/services/mailImportMapping";
import {
  IDLE_MAIL_IMPORT_STATE,
  isMailImportProgressPayload,
} from "../src/types/mailImport";

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({ workspace: { accounts: [] } }),
}));
vi.mock("../src/services/backendClient", () => ({ mailImportApi: {} }));

const done = { ...IDLE_MAIL_IMPORT_STATE, status: "completed" as const };

it("按当前邮箱显示核对进度，结束后区分已补齐和仍缺少的内容", () => {
  const source = {
    name: "one@example.test",
    client: "Foxmail",
    accountId: "a",
    imported: 0,
    updated: 1,
    failed: 0,
    skipped: 7,
    recovered: 1,
    incomplete: 1,
  };
  const active = mapSnapshot({
    ...done,
    status: "running",
    recoveryDone: 2,
    recoveryTotal: 4,
    recoveredCount: 1,
    sources: [{ ...source, status: "running" }],
  });
  const progress = renderToStaticMarkup(
    <MailImportProgressSection job={active} onExportFailures={vi.fn()} />,
  );
  expect(progress).toContain("正在补齐正文和附件");
  expect(progress).toContain("已核对 2 / 4 封邮件");
  expect(progress).toContain('aria-valuenow="50"');
  expect(progress).not.toContain("附件不完整");
  const result = mapSnapshot({
    ...active,
    status: "completed",
    updatedCount: 1,
    incompleteCount: 1,
    sources: [{ ...source, status: "completed" }],
  });
  const html = renderToStaticMarkup(
    <MailImportProgressSection job={result} onExportFailures={vi.fn()} />,
  );
  expect(html).toContain("已从邮箱取回 1 封完整邮件");
  expect(html).toContain("有 1 封邮件的附件不完整");
  expect(html).not.toContain("正在补齐");
  expect(isMailImportProgressPayload(active)).toBe(true);
  expect(isMailImportProgressPayload({ ...active, recoveryTotal: -1 })).toBe(
    false,
  );
  expect(
    isMailImportProgressPayload({
      ...result,
      sources: [{ ...result.sources?.[0], recovered: -1 }],
    }),
  ).toBe(false);
});

it("复导时分别说明已存在和缺少正文的邮件", () => {
  const job = {
    ...done,
    skippedDuplicate: 7,
    missingBodyCount: 1,
    sources: [
      {
        name: "one@example.test",
        client: "Foxmail",
        accountId: "a",
        status: done.status,
        imported: 0,
        skipped: 7,
        failed: 0,
        missingBody: 1,
      },
    ],
  };
  const html = renderToStaticMarkup(
    <MailImportProgressSection job={job} onExportFailures={vi.fn()} />,
  );
  expect(html).toContain("1 封邮件缺少正文");
  expect(html).not.toContain("邮件已存在");
  expect(html).not.toContain("未能完成导入");
  expect(importNotice(job)).toMatchObject({
    tone: "warning",
    title: "已跳过 7 封重复邮件",
    detail: "部分邮件未能导入",
  });
});

it("复导同时新增和更新时显示两项数量，并说明原件未取回", () => {
  const job = mapSnapshot({
    ...done,
    importedCount: 1,
    updatedCount: 123,
    recoveredCount: 124,
    sources: [
      {
        name: "demo@example.test",
        client: "Foxmail",
        accountId: "a",
        status: done.status,
        imported: 1,
        updated: 123,
        failed: 0,
        skipped: 2,
        recovered: 124,
        recoveryInterrupted: true,
      },
    ],
  });
  const html = renderToStaticMarkup(
    <MailImportProgressSection job={job} onExportFailures={vi.fn()} />,
  );
  expect(html).toContain("已导入 1 封，更新 123 封");
  expect(html).toContain("部分邮件暂时无法补齐，请稍后重试");
  expect(importNotice(job)).toMatchObject({
    tone: "warning",
    title: "已导入 1 封，更新 123 封",
  });
  expect(
    isMailImportProgressPayload({
      ...job,
      sources: [{ ...job.sources?.[0], recoveryInterrupted: "yes" }],
    }),
  ).toBe(false);
});

it("从文件导入后，结果和后台通知都提示缺少附件", () => {
  const job = { ...done, importedCount: 2, incompleteCount: 1, pstFolders: 2 };
  const html = renderToStaticMarkup(
    <MailImportProgressSection job={job} onExportFailures={vi.fn()} />,
  );
  expect(html).toContain("1 封邮件的附件不完整");
  expect(importNotice(job)).toMatchObject({
    tone: "warning",
    detail: "有 1 封邮件的附件不完整",
  });
});

it("导入过的 PST 再次上传时显示实际同步数量", () => {
  const job = {
    ...done,
    skippedDuplicate: 5,
    uploadRequested: true,
    uploadTotal: 5,
    uploadedCount: 3,
    alreadyRemote: 2,
  };
  expect(importNotice(job).title).toBe("已同步 5 封邮件");
});
