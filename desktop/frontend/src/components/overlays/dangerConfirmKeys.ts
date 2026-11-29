import type { DangerConfirmKind } from "../../types/ui";
import type { TranslationKey } from "../../i18n";
export const DANGER_KEYS: Record<
  DangerConfirmKind,
  readonly [TranslationKey, TranslationKey, TranslationKey]
> = {
  "mark-all-read": [
    "overlays.confirmMarkAllReadTitle",
    "overlays.confirmMarkAllReadDesc",
    "overlays.confirmMarkAllReadBtn",
  ],
  "remove-account": [
    "overlays.dangerRemoveAccTitle",
    "overlays.dangerRemoveAccDesc",
    "overlays.dangerRemoveAccConfirm",
  ],
  "delete-profile": [
    "overlays.dangerDeleteProfTitle",
    "overlays.dangerDeleteProfDesc",
    "overlays.dangerDeleteProfConfirm",
  ],
  "empty-trash": [
    "overlays.dangerEmptyTrashTitle",
    "overlays.dangerEmptyTrashDesc",
    "overlays.dangerEmptyTrashConfirm",
  ],
  "permanent-delete": [
    "overlays.dangerPermDeleteTitle",
    "overlays.dangerPermDeleteDesc",
    "overlays.dangerPermDeleteConfirm",
  ],
  "discard-draft": [
    "overlays.dangerDiscardDraftTitle",
    "overlays.dangerDiscardDraftDesc",
    "overlays.dangerDiscardDraftConfirm",
  ],
  "delete-label": [
    "overlays.dangerDeleteLabelTitle",
    "overlays.dangerDeleteLabelDesc",
    "overlays.dangerDeleteLabelConfirm",
  ],
  "wipe-local-data": [
    "overlays.dangerWipeDataTitle",
    "overlays.dangerWipeDataDesc",
    "overlays.dangerWipeDataConfirm",
  ],
  "no-subject-send": [
    "overlays.dangerNoSubjectTitle",
    "overlays.dangerNoSubjectDesc",
    "overlays.dangerNoSubjectConfirm",
  ],
};
