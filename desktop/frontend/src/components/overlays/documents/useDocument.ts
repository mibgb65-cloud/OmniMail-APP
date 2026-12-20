import { useEffect, useEffectEvent, useState } from "react";
import { useApp } from "../../../state/AppContext";
import { Events } from "@wailsio/runtime";
import { mailApi } from "../../../services/backendClient";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { AttachmentItem } from "../../../types/mail";
import type { Preview, PreviewState, Problem } from "./model";

const problems: Record<number, Problem> = {
  403: "locked",
  413: "limit",
  422: "invalid",
};

async function loadPreview(
  file: AttachmentItem,
  profile: string,
  signal: AbortSignal,
  update: (next: PreviewState) => void,
  onDownloaded: () => void,
) {
  const fail = (problem: Problem) => update({ status: "failed", problem });
  if (file.status === "oversized" || file.sizeBytes > 48 * 1024 * 1024)
    return fail("limit");
  const summary = () => {
    if (!file.previewSummary) return fail("unsupported");
    return update({
      status: "ready",
      content: { kind: "summary", pages: [{ text: file.previewSummary }] },
    });
  };
  if (!isWailsDesktop()) return summary();
  const url = `/omnimail-preview/${encodeURIComponent(file.id)}?profile=${encodeURIComponent(profile)}`;
  const read = () =>
    fetch(url, { cache: "no-store", redirect: "error", signal });
  let response = file.status === "ready" ? await read() : null;
  if (!response || response.status === 404) {
    signal.throwIfAborted();
    update({ status: "downloading" });
    try {
      const ready = await mailApi.downloadAttachment(file.id);
      if (ready.id !== file.id || ready.status !== "ready")
        return fail("downloadFailed");
    } catch {
      return fail("downloadFailed");
    }
    signal.throwIfAborted();
    onDownloaded();
    update({ status: "loading" });
    response = await read();
  }
  if (response.status === 415) return summary();
  if (!response.ok) return fail(problems[response.status] ?? "loadFailed");
  const mime = response.headers.get("content-type")?.split(";")[0];
  if (mime === "application/pdf") {
    const [{ loadPdf }, bytes] = await Promise.all([
      import("./pdf/loadPdf"),
      response.arrayBuffer(),
    ]);
    signal.throwIfAborted();
    try {
      const pdf = await loadPdf(bytes, signal);
      update({ status: "ready", content: { kind: "pdf", pages: [], pdf } });
    } catch (error) {
      return fail(
        error instanceof Error && error.name === "PasswordException"
          ? "locked"
          : "invalid",
      );
    }
    return;
  }
  if (mime !== "application/json") return fail("invalid");
  const content: Preview = await response.json();
  if (!Array.isArray(content?.pages) || !content.pages.length)
    return fail("invalid");
  update({ status: "ready", content });
}

export function useDocument(file: AttachmentItem, profile: string) {
  const { mailStore } = useApp();
  const onDownloaded = useEffectEvent(() => {
    void mailStore.reloadMessages();
  });
  const [state, setState] = useState<PreviewState>({ status: "loading" });
  const [progress, setProgress] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    const off = isWailsDesktop()
      ? Events.On("omnimail:attachment:progress", (ev) => {
          const data = ev.data as { attachmentId?: string; progress?: number };
          if (data?.attachmentId === file.id) setProgress(data.progress ?? 0);
        })
      : undefined;
    const update = (next: PreviewState) => {
      if (!signal.aborted) setState(next);
    };
    // 跳过开发模式立即卸载的首轮 effect，避免重复拉取远程附件。
    void Promise.resolve()
      .then(() => {
        if (!signal.aborted)
          return loadPreview(file, profile, signal, update, onDownloaded);
      })
      .catch(() => update({ status: "failed", problem: "loadFailed" }));
    return () => {
      controller.abort();
      off?.();
    };
  }, [file, profile]);
  return { state, progress };
}
