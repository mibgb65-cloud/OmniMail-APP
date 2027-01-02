import * as MailService from "../../bindings/omnimail/services/mailservice";
import type { ImportSyncTarget } from "../../bindings/omnimail/internal/syncer/models";
import { isWailsDesktop } from "../state/storageHelpers";
import {
  IDLE_MAIL_IMPORT_STATE,
  type MailImportJobState,
  type MailImportRequest,
  type MailImportScanSummary,
} from "../types/mailImport";

import { mapSnapshot, mapScanSummary } from "./mailImportMapping";
import type {
  ClientImportRequest,
  DiscoveryMode,
  MailClientPreview,
} from "../types/clientImport";

export const mailImportApi = {
  async pendingAccounts(jobId: string) {
    if (!isWailsDesktop()) return [];
    return (await MailService.PendingMailImportAccounts(jobId)) ?? [];
  },
  async previewSync(
    accountId: string,
    jobId: string,
    signal: AbortSignal,
    folderId?: string,
  ) {
    const request = folderId
      ? MailService.PreviewMailFolderSync(accountId, folderId)
      : MailService.PreviewMailImportSync(accountId, jobId);
    const cancel = () => void request.cancel();
    signal.addEventListener("abort", cancel, { once: true });
    try {
      return await request;
    } finally {
      signal.removeEventListener("abort", cancel);
    }
  },
  async syncImported(previewId: string, choice: boolean | ImportSyncTarget) {
    return mapSnapshot(
      typeof choice === "boolean"
        ? await MailService.StartMailImportSync(previewId, choice)
        : await MailService.StartMailImportSyncTo(previewId, choice),
    );
  },
  async discoverClients(
    mode: DiscoveryMode,
    previous: string,
    signal: AbortSignal,
  ): Promise<MailClientPreview | null> {
    if (!isWailsDesktop()) return { id: "", sources: [], notices: ["desktop"] };
    const request = MailService.DiscoverMailClients(mode, previous);
    const stop = () => void request.cancel();
    signal.addEventListener("abort", stop, { once: true });
    try {
      const preview = await request;
      if (!preview.id) return null;
      return {
        id: preview.id,
        sources: preview.sources ?? [],
        notices: preview.notices ?? [],
      };
    } finally {
      signal.removeEventListener("abort", stop);
    }
  },

  async pickFiles(): Promise<MailImportScanSummary> {
    if (!isWailsDesktop()) {
      return {
        rootPaths: ["/mock/foxmail/demo.eml"],
        emlCount: 1,
        mboxCount: 0,
        pstCount: 0,
        totalFiles: 1,
        totalBytes: 12480,
        subdirCount: 0,
        unsupportedSkip: 0,
      };
    }
    return mapScanSummary(await MailService.PickMailImportFiles());
  },

  async pickDirectory(): Promise<MailImportScanSummary> {
    if (!isWailsDesktop()) {
      return {
        rootPaths: ["/mock/foxmail-archive"],
        emlCount: 240,
        mboxCount: 1,
        pstCount: 0,
        totalFiles: 241,
        totalBytes: 42 * 1024 * 1024,
        subdirCount: 3,
        sampleSubdirs: ["收件箱", "项目归档", "账单"],
        unsupportedSkip: 0,
      };
    }
    return mapScanSummary(await MailService.PickMailImportDirectory());
  },

  async scanSources(paths: string[]): Promise<MailImportScanSummary> {
    if (!isWailsDesktop()) return mapScanSummary(null);
    return mapScanSummary(await MailService.ScanMailImportSources(paths));
  },

  async startImport(
    req: MailImportRequest | ClientImportRequest,
  ): Promise<MailImportJobState> {
    if ("previewId" in req)
      return mapSnapshot(await MailService.StartClientMailImport(req));
    if (!isWailsDesktop()) {
      return {
        ...IDLE_MAIL_IMPORT_STATE,
        jobId: `imp-mock-${Date.now()}`,
        status: "completed",
        accountId: req.accountId,
        targetFolder: req.targetFolder,
        totalFiles: req.paths.length,
        processedFiles: req.paths.length,
        discoveredMails: req.paths.length,
        importedCount: req.paths.length,
        startedAtMs: Date.now(),
        finishedAtMs: Date.now(),
      };
    }
    return mapSnapshot(await MailService.StartMailImport(req));
  },

  async cancelImport(jobId: string): Promise<MailImportJobState> {
    if (!isWailsDesktop()) return IDLE_MAIL_IMPORT_STATE;
    return mapSnapshot(await MailService.CancelMailImport(jobId));
  },

  async getState(): Promise<MailImportJobState> {
    if (!isWailsDesktop()) return IDLE_MAIL_IMPORT_STATE;
    return mapSnapshot(await MailService.GetMailImportState());
  },

  async resetState(): Promise<MailImportJobState> {
    if (!isWailsDesktop()) return IDLE_MAIL_IMPORT_STATE;
    return mapSnapshot(await MailService.ResetMailImportState());
  },

  async exportFailures(): Promise<string> {
    if (!isWailsDesktop()) return "";
    return (await MailService.ExportMailImportFailures()) ?? "";
  },
};
