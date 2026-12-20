import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ActionMenu } from "../src/components/common/ActionMenu";
import { Tooltip } from "../src/components/common/Tooltip";
import { RecipientInputRow } from "../src/components/compose/RecipientInputRow";
import { INITIAL_CONTACTS } from "../src/data/contacts";

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { activeProfileId: "personal" },
    composeStore: { draft: null },
  }),
}));

let root: Root;

beforeEach(() => {
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
});

function point(target: HTMLElement, type: string, pointerType: string) {
  const event = new MouseEvent(type, { bubbles: true });
  Object.defineProperty(event, "pointerType", { value: pointerType });
  target.dispatchEvent(event);
}

it("手指点按打开子菜单，鼠标移动可以切换和重新打开子菜单", async () => {
  await act(async () =>
    root.render(
      <ActionMenu
        x={10}
        y={10}
        onClose={vi.fn()}
        items={[
          {
            label: "标签",
            renderSubmenu: () => <div role="dialog" />,
            onSelect: vi.fn(),
          },
          { label: "归档", onSelect: vi.fn() },
        ]}
      />,
    ),
  );
  const [labels, archive] =
    document.querySelectorAll<HTMLButtonElement>('[role="menuitem"]');
  const picker = () => document.querySelector('[role="dialog"]');
  await act(async () => point(labels, "pointerover", "touch"));
  expect(picker()).toBeNull();
  await act(async () => labels.click());
  expect(picker()).not.toBeNull();
  await act(async () => point(archive, "pointerover", "mouse"));
  expect(picker()).toBeNull();
  await act(async () => point(labels, "pointerover", "mouse"));
  expect(picker()).not.toBeNull();
});

it("触摸不产生延迟提示，并能收起之前的鼠标提示", async () => {
  vi.useFakeTimers();
  await act(async () =>
    root.render(
      <Tooltip label="操作">
        <button>更多</button>
      </Tooltip>,
    ),
  );
  const button = document.querySelector("button")!;
  const tip = () => document.querySelector('[role="tooltip"]');
  for (const pointer of ["touch", "mouse"]) {
    await act(async () => {
      point(button, "pointerover", pointer);
      vi.advanceTimersByTime(500);
    });
    expect(Boolean(tip())).toBe(pointer === "mouse");
  }
  await act(async () => point(button, "pointerdown", "touch"));
  expect(tip()).toBeNull();
});

it("在建议项上按下时保留输入焦点，完成点按后只添加一次收件人", async () => {
  const change = vi.fn();
  const person = INITIAL_CONTACTS[0];
  await act(async () =>
    root.render(
      <RecipientInputRow
        field="to"
        label="收件人"
        values={[]}
        contacts={[person]}
        onChange={change}
      />,
    ),
  );
  const input = document.querySelector("input")!;
  await act(async () => {
    input.focus();
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )!.set!.call(input, "@");
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
  const item = document.querySelector<HTMLButtonElement>(".context-menu-item")!;
  const down = new MouseEvent("mousedown", { bubbles: true, cancelable: true });
  await act(async () => {
    item.dispatchEvent(down);
  });
  expect(down.defaultPrevented).toBe(true);
  expect(change).not.toHaveBeenCalled();
  await act(async () => item.click());
  expect(change).toHaveBeenCalledExactlyOnceWith([
    person.name + " <" + person.email + ">",
  ]);
  expect(input.value).toBe("");
});
