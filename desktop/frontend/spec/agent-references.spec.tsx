import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { useAgentReferences } from "../src/state/useAgentReferences";
import {
  activeMention,
  referenceSnapshot,
} from "../src/components/ai/references/targets";
import {
  mergeActivity,
  type Activity,
} from "../src/components/ai/collaboration/activity";

it("引用按会话隔离，首次发送后只清除已发送的项目，切换空间清空引用", async () => {
  const root = createRoot(document.createElement("div"));
  const open = vi.fn();
  let refs: ReturnType<typeof useAgentReferences>;
  function Harness({
    session,
    profile = "work",
  }: {
    session: string;
    profile?: string;
  }) {
    refs = useAgentReferences({
      profile,
      session,
      engine: "codex",
      locked: false,
      open,
      onLimit: vi.fn(),
      snapshot: () => ({
        profileId: profile,
        screen: "mail",
        selectedMailId: "live",
      }),
    });
    return null;
  }
  const add = (id: string) =>
    act(async () => {
      refs.add({ kind: "attachment", id, label: "同名附件.xlsx" }, true);
    });
  const show = (session: string, profile = "work") =>
    act(async () =>
      root.render(<Harness session={session} profile={profile} />),
    );
  try {
    await show("");
    await add("a");
    await add("a");
    const sent = refs!.consume;
    expect(refs!.selected).toHaveLength(1);
    await show("new");
    await add("b");
    expect(refs!.target().references?.map((x) => x.id)).toEqual(["a", "b"]);
    await act(async () => sent());
    expect(refs!.target().references).toEqual([
      { kind: "attachment", id: "b" },
    ]);
    await show("other");
    expect(refs!.selected).toHaveLength(0);
    await show("new");
    expect(refs!.selected[0].id).toBe("b");
    await show("new", "personal");
    expect(refs!.selected).toHaveLength(0);
    expect(refs!.target().selectedMailId).toBe("live");
  } finally {
    await act(async () => root.unmount());
  }
});

it("明确指定的目标优先，发送上下文不携带候选标签或旧窗口的邮件 ID", () => {
  const current = { screen: "mail", selectedMailId: "old", profileId: "work" };
  const selected = referenceSnapshot(current, [
    {
      kind: "calendar",
      id: "meeting",
      accountId: "account",
      label: "内部标题",
    },
  ]);
  expect(selected.selectedMailId).toBeUndefined();
  expect(selected.screen).toBe("calendar");
  expect(selected.references).toEqual([
    { kind: "calendar", id: "meeting", accountId: "account" },
  ]);
  expect(referenceSnapshot(current, [])).toEqual(current);
  expect(activeMention("请查看＠待办", 6)?.query).toBe("待办");
  expect(activeMention("team@example.test", 17)).toBeUndefined();
  expect(activeMention("复核 @周报\n另起一行", 14)).toBeUndefined();
});

it("并行读取按调用 ID 配对，迟到的开始事件不能覆盖已完成的预览", () => {
  const first: Activity = {
    profileId: "work",
    sessionId: "s",
    turnId: "t",
    callId: "first",
    startedAt: 1,
    tool: "read_attachment",
    status: "running",
  };
  const second = { ...first, callId: "second" };
  const two = mergeActivity([first], second);
  const done = mergeActivity(two, {
    ...second,
    status: "allowed",
    preview: "第二份正文",
  });
  expect(mergeActivity(done, second)).toBe(done);
  expect(done[0].status).toBe("running");
  expect(
    mergeActivity(done, {
      ...first,
      status: "allowed",
      preview: "第一份正文",
    }).map((x) => x.preview),
  ).toEqual(["第一份正文", "第二份正文"]);
});
