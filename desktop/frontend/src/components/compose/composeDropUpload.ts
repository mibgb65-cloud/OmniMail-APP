import type { TemplateParams, TranslationKey } from "../../i18n";
import { parseBackendError } from "../../services/backendClient";
import {
  composeMediaApi,
  formatFileBytes,
  MAX_INLINE_IMAGE_BYTES,
  MAX_TOTAL_ATTACHMENTS_BYTES,
} from "../../services/composeMediaApi";
import {
  isInlineImageCandidate,
  type DesktopDroppedFileDTO,
} from "../../services/fileDropEvents";
import type { ComposeDraftState } from "../../types/settings";

export interface ComposeDropToast {
  tone: "info" | "success" | "warning" | "danger";
  title: string;
  detail?: string;
}

export interface ComposeAttachmentUploadDeps {
  t: (key: TranslationKey, params?: TemplateParams) => string;
  pushToast: (toast: ComposeDropToast) => void;
  appendAttachments: (
    incoming: ComposeDraftState["attachments"],
    targetDraftId?: string,
  ) => number;
  onInsertInlineImage: (
    url: string,
    contentId: string,
    filename: string,
  ) => void;
}

function warnIfOverAttachmentQuota(
  totalBytes: number,
  deps: Pick<ComposeAttachmentUploadDeps, "t" | "pushToast">,
): void {
  if (totalBytes > MAX_TOTAL_ATTACHMENTS_BYTES) {
    deps.pushToast({
      tone: "warning",
      title: deps.t("toasts.attExceeds25MbTitle"),
      detail: deps.t("toasts.attExceeds25MbDetail"),
    });
  }
}

export function uploadComposeInlineImageFile(
  draftId: string,
  file: File,
  deps: Pick<
    ComposeAttachmentUploadDeps,
    "t" | "pushToast" | "onInsertInlineImage"
  >,
): void {
  if (file.size > MAX_INLINE_IMAGE_BYTES) {
    deps.pushToast({
      tone: "warning",
      title: deps.t("compose.inlineImageTooLarge"),
    });
    return;
  }
  void composeMediaApi
    .saveDraftInlineImage(draftId, file)
    .then((res) =>
      deps.onInsertInlineImage(res.url, res.contentId, res.filename),
    )
    .catch((err) =>
      deps.pushToast({
        tone: "warning",
        title: deps.t("compose.inlineImageUploadFailed"),
        detail: parseBackendError(err).message,
      }),
    );
}

export async function uploadComposeBrowserAttachmentFiles(
  draftId: string,
  files: File[],
  deps: ComposeAttachmentUploadDeps,
): Promise<void> {
  if (files.length === 0) return;
  const added: ComposeDraftState["attachments"] = [];
  for (const file of files) {
    try {
      const saved = await composeMediaApi.saveDraftAttachmentFile(
        draftId,
        file,
      );
      added.push(saved);
    } catch (err) {
      deps.pushToast({
        tone: "danger",
        title: deps.t("compose.dropAttachmentFailed"),
        detail: parseBackendError(err).message,
      });
    }
  }
  if (added.length === 0) return;
  const total = deps.appendAttachments(added, draftId);
  warnIfOverAttachmentQuota(total, deps);
}

export function applyNativeDroppedFilesToCompose(
  draftId: string,
  files: DesktopDroppedFileDTO[],
  inlineImagesMode: boolean,
  deps: ComposeAttachmentUploadDeps,
): void {
  if (files.length === 0) return;
  const inlineTargets = inlineImagesMode
    ? files.filter((f) => isInlineImageCandidate(f.mimeType, f.name))
    : [];
  const attachmentTargets = inlineImagesMode
    ? files.filter((f) => !isInlineImageCandidate(f.mimeType, f.name))
    : files;

  for (const img of inlineTargets) {
    if (img.sizeBytes > MAX_INLINE_IMAGE_BYTES) {
      deps.pushToast({
        tone: "warning",
        title: deps.t("compose.inlineImageTooLarge"),
      });
      continue;
    }
    void composeMediaApi
      .saveDraftInlineImageFromPath(draftId, img.path)
      .then((res) =>
        deps.onInsertInlineImage(res.url, res.contentId, res.filename),
      )
      .catch((err) =>
        deps.pushToast({
          tone: "warning",
          title: deps.t("compose.inlineImageUploadFailed"),
          detail: parseBackendError(err).message,
        }),
      );
  }

  if (attachmentTargets.length === 0) return;
  const now = Date.now();
  const added: ComposeDraftState["attachments"] = attachmentTargets.map(
    (f, idx) => ({
      id: `att-${now}-${idx}-${Math.random().toString(36).slice(2, 6)}`,
      name: f.name,
      sizeBytes: f.sizeBytes,
      sizeText: f.sizeText || formatFileBytes(f.sizeBytes),
      filePath: f.path,
      mimeType: f.mimeType || "application/octet-stream",
      status: "ready",
    }),
  );
  const total = deps.appendAttachments(added, draftId);
  warnIfOverAttachmentQuota(total, deps);
}
