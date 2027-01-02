import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { useFiledMailNotice } from "../src/state/useFiledMailNotice";
import type { ToastNotice } from "../src/types/ui";

const events = vi.hoisted(() => ({ on: vi.fn(), off: vi.fn() }));
vi.mock("@wailsio/runtime", () => ({ Events: { On: events.on } }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

it("归类提醒只打开当前空间的目标邮件，锁定时清理并停用旧操作", async () => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  const open = vi.fn();
  const pushToast = vi
    .fn<(notice: Omit<ToastNotice, "id">) => string>()
    .mockReturnValue("toast");
  const dismissToast = vi.fn();
  events.on.mockReturnValue(events.off);
  function Probe({ profile }: { profile: string }) {
    useFiledMailNotice(profile, { pushToast, dismissToast }, open);
    return null;
  }
  const root = createRoot(document.createElement("div"));
  try {
    await act(async () => root.render(<Probe profile="work" />));
    const [name, receive] = events.on.mock.calls[0];
    expect(name).toBe("omnimail:mail:filed");
    const target = { profileId: "work", accountId: "a", mailId: "msg-1" };
    const data = {
      ...target,
      count: 1,
      folderName: "客户/欧洲",
      accountTag: "业务",
    };
    receive({ data: { ...data, profileId: "other" } });
    receive({ data: { ...data, count: 0 } });
    receive({ data: { ...data, mailId: "ab/c" } });
    receive({ data: { ...data, folderName: "客户\n欧洲" } });
    expect(pushToast).not.toHaveBeenCalled();
    receive({ data });
    expect(pushToast.mock.calls[0][0].detail).toBe("业务 · 客户/欧洲");
    pushToast.mock.calls[0][0].onAction?.();
    expect(open).toHaveBeenCalledWith(target);
    receive({ data: { ...data, count: 3, mailId: "msg-3" } });
    const latest = pushToast.mock.calls[1][0];
    expect(latest.title).toContain("3");
    expect(latest.detail).toContain(data.folderName);
    latest.onAction?.();
    expect(open).toHaveBeenLastCalledWith({ ...target, mailId: "msg-3" });
    await act(async () => root.render(<Probe profile="" />));
    expect(events.off).toHaveBeenCalledOnce();
    expect(dismissToast).toHaveBeenCalledWith("toast");
    latest.onAction?.();
    receive({ data });
    expect(open).toHaveBeenCalledTimes(2);
    expect(pushToast).toHaveBeenCalledTimes(2);
  } finally {
    act(() => root.unmount());
    vi.unstubAllGlobals();
  }
});
