import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, it, expect, vi } from "vitest";
import { Checkbox } from "../src/components/common/Checkbox";
import { SwitchRow } from "../src/components/settings/SwitchRow";
import { Button } from "../src/components/ui/button";
import { MailRows } from "../src/components/mail/MailRows";
import type { AppContextValue } from "../src/state/AppContext";
import { INITIAL_MAILS } from "../src/data/mails";

const renderCard = vi.hoisted(() => vi.fn());
vi.mock("../src/components/mail/MailCard", () => ({
  MailCard: ({
    mail,
    onSelect,
    checked,
  }: {
    mail: { id: string };
    onSelect: () => void;
    checked: boolean;
  }) => {
    renderCard(mail.id);
    return (
      <button onClick={onSelect} aria-pressed={checked}>
        {mail.id}
      </button>
    );
  },
}));
let root: Root;
let host: HTMLDivElement;
beforeEach(() => {
  host = document.createElement("div");
  document.body.append(host);
  root = createRoot(host);
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
  vi.clearAllMocks();
});

it("写信时复用邮件行，点击复用行调用新操作，勾选变化只刷新相关项", () => {
  const mails = INITIAL_MAILS.slice(0, 3);
  const build = (openMail: () => void, checkedIds: string[]) => {
    const mailStore = {
      filteredMails: mails,
      selectedMail: mails[0],
      checkedIds,
      openMail,
      toggleChecked: vi.fn(),
      toggleStar: vi.fn(),
    } as unknown as AppContextValue["mailStore"];
    const aiStore = {
      hasMailSummary: () => false,
    } as unknown as AppContextValue["aiStore"];
    const agentBridge = {
      highlightedIdSet: new Set(),
    } as unknown as AppContextValue["agentBridge"];
    act(() =>
      root.render(
        <MailRows
          mailStore={mailStore}
          aiStore={aiStore}
          agentBridge={agentBridge}
          compact={false}
          onContextMenu={vi.fn()}
        />,
      ),
    );
  };
  const oldAction = vi.fn(),
    newAction = vi.fn();
  build(oldAction, [mails[0].id]);
  renderCard.mockClear();
  build(newAction, [mails[0].id]);
  expect(renderCard).not.toHaveBeenCalled();
  act(() => host.querySelectorAll("button")[1].click());
  expect(oldAction).not.toHaveBeenCalled();
  expect(newAction).toHaveBeenCalledWith(mails[1].id);
  build(newAction, [mails[0].id, mails[1].id]);
  expect(renderCard.mock.calls).toEqual([[mails[1].id]]);
  expect(host.querySelectorAll("button")[1].getAttribute("aria-pressed")).toBe(
    "true",
  );
});

it("混合勾选不会冒泡打开邮件，开关保留禁用状态，普通按钮不提交表单", () => {
  const change = vi.fn(),
    rowClick = vi.fn(),
    submit = vi.fn();
  act(() =>
    root.render(
      <>
        <div onClick={rowClick}>
          <Checkbox
            ariaLabel="选择"
            checked={false}
            indeterminate
            onChange={change}
          />
        </div>
        <SwitchRow heading="开关" checked disabled onChange={change} />
        <form
          onSubmit={(e) => {
            e.preventDefault();
            submit();
          }}
        >
          <Button>普通</Button>
          <Button type="submit">提交</Button>
        </form>
      </>,
    ),
  );
  const checkbox = host.querySelector<HTMLButtonElement>('[role="checkbox"]')!;
  expect(checkbox.getAttribute("aria-checked")).toBe("mixed");
  act(() => checkbox.click());
  expect(change).toHaveBeenCalledWith(true);
  expect(rowClick).not.toHaveBeenCalled();
  const toggle = host.querySelector<HTMLButtonElement>('[role="switch"]')!;
  expect(toggle.getAttribute("data-state")).toBe("checked");
  act(() => toggle.click());
  expect(change).toHaveBeenCalledTimes(1);
  const [plain, send] = Array.from(
    host.querySelectorAll("form button"),
  ) as HTMLButtonElement[];
  act(() => plain.click());
  expect(submit).not.toHaveBeenCalled();
  act(() => send.click());
  expect(submit).toHaveBeenCalledTimes(1);
});
