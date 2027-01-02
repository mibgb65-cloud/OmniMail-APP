import type { MailImportJobState } from "./mailImport";

export function computeMailImportPercent(state: MailImportJobState): number {
  if (state.status === "completed") return 100;
  const limit = state.uploadRequested ? 50 : 100;
  if (
    state.syncOnly ||
    state.uploading ||
    (state.uploadRequested &&
      state.processedFiles === state.totalFiles &&
      state.totalFiles > 0)
  ) {
    const done =
      state.uploadedCount + state.alreadyRemote + (state.uploadSkipped ?? 0);
    const start = state.syncOnly ? 0 : 50;
    return Math.min(
      99,
      start +
        Math.round(((100 - start) * done) / Math.max(1, state.uploadTotal)),
    );
  }
  if (state.totalBytes > 0 && state.processedBytes > 0)
    return Math.min(
      99,
      Math.max(
        1,
        Math.round((state.processedBytes / state.totalBytes) * limit),
      ),
    );
  if (state.totalFiles > 0 && state.processedFiles > 0)
    return Math.min(
      99,
      Math.max(
        1,
        Math.round((state.processedFiles / state.totalFiles) * limit),
      ),
    );
  return state.status === "running" ? 5 : 0;
}
