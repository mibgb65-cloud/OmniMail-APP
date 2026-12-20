import * as MailService from "../../bindings/omnimail/services/mailservice";
import { isWailsDesktop } from "../state/storageHelpers";
import {
  IDLE_MAIL_IMPORT_STATE,
  type MailImportJobState,
  type MailImportRequest,
  type MailImportScanSummary,
  type MailImportStatus,
} from "../types/mailImport";

function normalizeStatus(raw: string): MailImportStatus {
  switch (raw) {
    case "scanning":
    case "running":
    case "completed":
    case "cancelled":
    case "failed":
      return raw;
    default:
      return "idle";
  }
}

function mapSnapshot(raw: unknown): MailImportJobState {
  if (!raw || typeof raw !== "object") return IDLE_MAIL_IMPORT_STATE;
  const r = raw as Record<string, unknown>;
  return {
    jobId: String(r.jobId ?? ""),
    status: normalizeStatus(String(r.status ?? "idle")),
    accountId: String(r.accountId ?? ""),
    targetFolder: String(r.targetFolder ?? "archive"),
    totalFiles: Number(r.totalFiles ?? 0),
    processedFiles: Number(r.processedFiles ?? 0),
    discoveredMails: Number(r.discoveredMails ?? 0),
    importedCount: Number(r.importedCount ?? 0),
    skippedDuplicate: Number(r.skippedDuplicate ?? 0),
    failedCount: Number(r.failedCount ?? 0),
    uploading: r.uploading === true,
    uploadRequested: r.uploadRequested === true,
    pstFolders: Number(r.pstFolders ?? 0),
    skippedNonMail: Number(r.skippedNonMail ?? 0),
    uploadTotal: Number(r.uploadTotal ?? 0),
    uploadedCount: Number(r.uploadedCount ?? 0),
    alreadyRemote: Number(r.alreadyRemote ?? 0),
    uploadFailed: Number(r.uploadFailed ?? 0),
    cloudFolders: Number(r.cloudFolders ?? 0),
    totalBytes: Number(r.totalBytes ?? 0),
    processedBytes: Number(r.processedBytes ?? 0),
    currentSource: r.currentSource ? String(r.currentSource) : undefined,
    startedAtMs: Number(r.startedAtMs ?? 0),
    finishedAtMs: r.finishedAtMs ? Number(r.finishedAtMs) : undefined,
    errorMessage: r.errorMessage ? String(r.errorMessage) : undefined,
    failures: Array.isArray(r.failures)
      ? r.failures.map((item) => {
          const f = item as Record<string, unknown>;
          return {
            source: String(f.source ?? ""),
            reason: String(f.reason ?? ""),
          };
        })
      : undefined,
  };
}

function mapScanSummary(raw: unknown): MailImportScanSummary {
  if (!raw || typeof raw !== "object") {
    return {
      rootPaths: [],
      emlCount: 0,
      mboxCount: 0,
      pstCount: 0,
      totalFiles: 0,
      totalBytes: 0,
      subdirCount: 0,
      unsupportedSkip: 0,
    };
  }
  const r = raw as Record<string, unknown>;
  return {
    rootPaths: Array.isArray(r.rootPaths) ? r.rootPaths.map(String) : [],
    emlCount: Number(r.emlCount ?? 0),
    mboxCount: Number(r.mboxCount ?? 0),
    pstCount: Number(r.pstCount ?? 0),
    totalFiles: Number(r.totalFiles ?? 0),
    totalBytes: Number(r.totalBytes ?? 0),
    subdirCount: Number(r.subdirCount ?? 0),
    sampleSubdirs: Array.isArray(r.sampleSubdirs)
      ? r.sampleSubdirs.map(String)
      : undefined,
    unsupportedSkip: Number(r.unsupportedSkip ?? 0),
  };
}

export const mailImportApi = {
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

  async startImport(req: MailImportRequest): Promise<MailImportJobState> {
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
