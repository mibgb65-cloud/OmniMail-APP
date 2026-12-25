import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { DownloadProgress } from "../src/components/common/DownloadProgress";
import { ToastStack } from "../src/components/common/ToastStack";
import { TopBarSendProgress } from "../src/components/shell/TopBarSendProgress";
import { setCurrentLanguage } from "../src/i18n";
import { composeApi } from "../src/services/backendClient";
import { showSendWindow } from "../src/state/sendWindow";
import {
  clearTransfers,
  updateDownload,
  updateSending,
} from "../src/state/transferProgress";
import { useToasts } from "../src/state/useToasts";

vi.mock("../src/services/backendClient", () => ({
  composeApi: { sendNow: vi.fn(), undoSend: vi.fn() },
  parseBackendError: vi.fn(),
}));
let root: Root;
let notices: ReturnType<typeof useToasts>;
function Host() {
  notices = useToasts();
  return (
    <ToastStack
      toasts={notices.toasts}
      onDismiss={notices.dismissToast}
      onPause={notices.pauseToast}
      onResume={notices.resumeToast}
    />
  );
}
beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.useFakeTimers();
  setCurrentLanguage("zh-CN");
  root = createRoot(document.body.appendChild(document.createElement("div")));
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
  clearTransfers();
  vi.useRealTimers();
  vi.clearAllMocks();
});

it("在服务器截止时间内立即发送原任务，快速连点只能执行一次", async () => {
  act(() => root.render(<Host />));
  const job = {
    id: "undo",
    notBeforeAt: Date.now() + 8250,
    state: "undo_pending",
  };
  act(() =>
    showSendWindow(job, "test", () => true, vi.fn(), notices.pushToast),
  );
  expect(document.body.textContent).toContain("9 秒后发送");
  const buttons = Array.from(document.querySelectorAll("button"));
  const send = buttons.find((b) => b.textContent === "立即发送")!;
  const undo = buttons.find((b) => b.textContent === "撤销发送")!;
  await act(async () => {
    send.click();
    send.click();
    undo.click();
  });
  expect(composeApi.sendNow).toHaveBeenCalledExactlyOnceWith("undo");
  expect(composeApi.undoSend).not.toHaveBeenCalled();
  act(() => vi.advanceTimersByTime(200));
  expect(document.querySelector(".toast-item")).toBeNull();
});

it("悬停不能延长真实撤销窗口，过期和定时任务不显示立即发送", () => {
  act(() => root.render(<Host />));
  const job = {
    id: "undo",
    notBeforeAt: Date.now() + 10000,
    state: "undo_pending",
  };
  act(() =>
    showSendWindow(job, "test", () => true, vi.fn(), notices.pushToast),
  );
  act(() => {
    document
      .querySelector(".toast-item")!
      .dispatchEvent(new MouseEvent("mouseover", { bubbles: true }));
    vi.advanceTimersByTime(8000);
  });
  expect(document.body.textContent).toContain("2 秒后发送");
  act(() => vi.advanceTimersByTime(2200));
  act(() =>
    showSendWindow(job, "test", () => true, vi.fn(), notices.pushToast),
  );
  act(() =>
    showSendWindow(
      { ...job, state: "scheduled", notBeforeAt: Date.now() + 10000 },
      "test",
      () => true,
      vi.fn(),
      notices.pushToast,
    ),
  );
  expect(document.querySelector(".toast-item")).toBeNull();
  expect(composeApi.sendNow).not.toHaveBeenCalled();
});

it("按真实字节显示上传比例，等待服务器时不展示虚构百分比，失败清除", () => {
  act(() => root.render(<TopBarSendProgress />));
  const event = {
    jobId: "a",
    stage: "uploading",
    writtenBytes: 1024,
    totalBytes: 4096,
  };
  act(() => updateSending(event));
  expect(
    document.querySelector("[role=progressbar]")?.getAttribute("aria-valuenow"),
  ).toBe("25");
  act(() => {
    updateSending({ ...event, writtenBytes: 5000 });
    vi.advanceTimersByTime(5000);
  });
  expect(document.body.textContent).toContain("上传 25%");
  act(() =>
    updateSending({ ...event, stage: "confirming", writtenBytes: 4096 }),
  );
  expect(document.body.textContent).toContain("等待服务器确认");
  expect(document.body.textContent).not.toContain("%");
  act(() => updateSending({ ...event, stage: "finished" }));
  expect(document.querySelector(".send-progress")).toBeNull();
  act(() => updateSending({ ...event, stage: "sent", writtenBytes: 4096 }));
  expect(document.body.textContent).toContain("邮件已发送");
  act(() =>
    updateSending({
      ...event,
      jobId: "b",
      stage: "sending",
      writtenBytes: 0,
      totalBytes: 0,
    }),
  );
  act(() => vi.advanceTimersByTime(2000));
  expect(document.body.textContent).toContain("正在发送");
});

it("另一封邮件完成后保留正在上传的邮件及其进度", () => {
  act(() => root.render(<TopBarSendProgress />));
  const a = { jobId: "a", stage: "uploading", writtenBytes: 1, totalBytes: 4 };
  const b = { jobId: "b", stage: "uploading", writtenBytes: 3, totalBytes: 4 };
  act(() => {
    updateSending(a);
    updateSending(b);
    updateSending({ ...b, stage: "sent", writtenBytes: 4 });
    vi.advanceTimersByTime(2000);
  });
  expect(document.body.textContent).toContain("上传 25%");
  act(() => {
    updateSending(b);
    updateSending({ ...a, stage: "finished" });
  });
  expect(document.body.textContent).toContain("上传 75%");
});

it("下载按任务、账号和文件夹筛选，停顿时速度归零，结束时清理", () => {
  const event = {
    id: "a",
    accountId: "a",
    folder: "inbox",
    scope: "older",
    batchDone: 3,
    batchTotal: 20,
    downloadedBytes: 1048576,
    bytesPerSecond: 2048,
    finished: false,
  };
  updateDownload(event);
  updateDownload({ ...event, id: "b", accountId: "b" });
  updateDownload({ ...event, id: "c", scope: "full" });
  updateDownload({ ...event, id: "d", folder: "sent" });
  act(() =>
    root.render(
      <DownloadProgress accountId="a" scope="older" folder="inbox" />,
    ),
  );
  expect(document.body.textContent).toContain("2 KB/s");
  expect(document.body.textContent).toContain("已下载 1.0 MB");
  expect(document.body.textContent).toContain("本批 3/20 封");
  act(() => updateDownload({ ...event, bytesPerSecond: 0, batchDone: 4 }));
  act(() => updateDownload({ ...event, bytesPerSecond: -1, batchDone: 40 }));
  expect(document.querySelector("progress")!.value).toBe(4);
  expect(document.body.textContent).toContain("0 B/s");
  act(() => updateDownload({ ...event, finished: true }));
  expect(document.body.textContent).toBe("");
  act(() => root.render(<DownloadProgress scope="older" folder="inbox" />));
  expect(document.querySelector("progress")!.value).toBe(3);
  act(() => clearTransfers());
  expect(document.body.textContent).toBe("");
});
