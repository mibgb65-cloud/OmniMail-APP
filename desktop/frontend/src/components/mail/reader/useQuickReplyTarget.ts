import { useMemo, useState } from "react";
import type { TranslationKey } from "../../../i18n";
import type { MailItem } from "../../../types/mail";
import {
  resolveReplyTargets,
  validateRecipientTokens,
} from "../../../utils/replyTarget";

type TranslateFn = (
  key: TranslationKey,
  params?: Record<string, string | number>,
) => string;

export function useQuickReplyTarget(mail: MailItem, t: TranslateFn) {
  const [override, setOverride] = useState<{
    mailId: string;
    recipients: string[];
  } | null>(null);
  const [editor, setEditor] = useState<{
    mailId: string;
    open: boolean;
    value: string;
    error: string | null;
  } | null>(null);

  const resolved = useMemo(
    () =>
      resolveReplyTargets({
        senderName: mail.senderName,
        senderEmail: mail.senderEmail,
        replyTo: mail.replyTo,
        rawHeaders: mail.rawHeaders,
      }),
    [mail.senderName, mail.senderEmail, mail.replyTo, mail.rawHeaders],
  );

  const isEdited = override?.mailId === mail.id;
  const activeRecipients = isEdited ? override.recipients : resolved.recipients;
  const validation = useMemo(
    () => validateRecipientTokens(activeRecipients),
    [activeRecipients],
  );

  const editing = editor?.mailId === mail.id && editor.open;
  const editInput =
    editor?.mailId === mail.id ? editor.value : activeRecipients.join(", ");
  const editError = editor?.mailId === mail.id ? editor.error : null;

  const hasValidTarget =
    validation.valid.length > 0 && validation.invalid.length === 0;
  const canSendTarget = useMemo(() => {
    if (!editing) return hasValidTarget;
    const check = validateRecipientTokens(editInput);
    return check.valid.length > 0 && check.invalid.length === 0;
  }, [editing, editInput, hasValidTarget]);

  const startEdit = () => {
    setEditor({
      mailId: mail.id,
      open: true,
      value: activeRecipients.join(", "),
      error: null,
    });
  };

  const setEditInput = (value: string) => {
    setEditor({
      mailId: mail.id,
      open: true,
      value,
      error: null,
    });
  };

  const commitEdit = (): string[] | null => {
    const parsed = validateRecipientTokens(editInput);
    if (parsed.allTokens.length === 0) {
      setEditor({
        mailId: mail.id,
        open: true,
        value: editInput,
        error: t("reader.quickReplyMissingTargetWarn"),
      });
      return null;
    }
    if (parsed.invalid.length > 0 || parsed.valid.length === 0) {
      setEditor({
        mailId: mail.id,
        open: true,
        value: editInput,
        error: t("reader.quickReplyInvalidTargetWarn", {
          invalid: parsed.invalid.join(", ") || editInput.trim(),
        }),
      });
      return null;
    }
    setOverride({ mailId: mail.id, recipients: parsed.valid });
    setEditor(null);
    return parsed.valid;
  };

  const cancelEdit = () => setEditor(null);

  const resetTarget = () => {
    setOverride(null);
    setEditor(null);
  };

  const resolveForSend = (): string[] | null => {
    if (editing) return commitEdit();
    return hasValidTarget ? validation.valid : null;
  };

  const resolveForFullCompose = (): string[] => {
    if (editing) {
      const parsed = validateRecipientTokens(editInput);
      if (parsed.valid.length > 0) return parsed.valid;
    }
    return validation.valid;
  };

  return {
    recipients: validation.valid,
    invalidTokens: validation.invalid,
    source: resolved.source,
    isEdited,
    canReset: isEdited && resolved.recipients.length > 0,
    editing,
    editInput,
    editError,
    hasValidTarget,
    canSendTarget,
    startEdit,
    setEditInput,
    commitEdit,
    cancelEdit,
    resetTarget,
    resolveForSend,
    resolveForFullCompose,
  };
}

export type QuickReplyTargetController = ReturnType<typeof useQuickReplyTarget>;
