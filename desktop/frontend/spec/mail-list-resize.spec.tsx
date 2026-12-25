import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { MailListResizeHandle } from "../src/components/mail/MailListResizeHandle";
import {
  clampMailListWidth,
  MailListResizeContext,
} from "../src/components/shell/useMailListLayout";
import { useWorkspaceStageLayout } from "../src/components/shell/useWorkspaceStageLayout";

const key = "omnimail.mail-list-width";
const stage = { current: document.createElement("div") };
let root: Root;
let measure: () => void;
let stageWidth: number;

function Harness({ aiOpen = false, visible = true }) {
  const { mailList, aiPanel, gridStyle } = useWorkspaceStageLayout(
    stage,
    "wide",
    true,
    true,
    aiOpen,
  );
  return (
    <main
      style={gridStyle}
      data-dragging={mailList.isResizing}
      data-ai={aiPanel.width}
    >
      <MailListResizeContext.Provider value={mailList.resize}>
        {visible && <MailListResizeHandle />}
      </MailListResizeContext.Provider>
    </main>
  );
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      constructor(callback: () => void) {
        measure = callback;
      }
      observe() {}
      disconnect() {}
    },
  );
  localStorage.clear();
  stageWidth = 1600;
  stage.current.style.setProperty("--mail-list-width", "328px");
  Object.defineProperty(stage.current, "clientWidth", {
    configurable: true,
    get: () => stageWidth,
  });
  document.body.append(stage.current);
  root = createRoot(stage.current);
});

afterEach(async () => {
  await act(async () => root.unmount());
  stage.current.remove();
  localStorage.clear();
  vi.unstubAllGlobals();
});

const handle = () =>
  stage.current.querySelector<HTMLElement>('[role="separator"]')!;
const width = () => Number(handle().getAttribute("aria-valuenow"));
const grid = () => stage.current.querySelector("main")!;

function dispatch(event: Event) {
  act(() => {
    handle().dispatchEvent(event);
  });
}

function pointer(type: string, clientX: number, pointerId = 1) {
  dispatch(
    Object.assign(new MouseEvent(type, { bubbles: true, clientX }), {
      pointerId,
      isPrimary: pointerId === 1,
    }),
  );
}

function press(key: string, shiftKey = false) {
  dispatch(new KeyboardEvent("keydown", { bubbles: true, key, shiftKey }));
}

it("整像素宽度受 220–480、可用空间和非法输入共同约束", () => {
  expect(clampMailListWidth(0)).toBe(220);
  expect(clampMailListWidth(242.8)).toBe(243);
  expect(clampMailListWidth(500, 800)).toBe(480);
  expect(clampMailListWidth(400, 312.8)).toBe(312);
  expect(clampMailListWidth(350, 120)).toBe(220);
  expect(clampMailListWidth(NaN, 255)).toBe(255);
  expect(clampMailListWidth(Infinity)).toBe(328);
  expect(clampMailListWidth(370, NaN)).toBe(370);
});

it("指针捕获后可双向拖动，仅在松手时保存，取消后停止响应", () => {
  act(() => root.render(<Harness />));
  handle().setPointerCapture = vi.fn();
  pointer("pointerdown", 600);
  expect(handle().setPointerCapture).toHaveBeenCalledWith(1);
  pointer("pointermove", 508);
  expect(width()).toBe(236);
  expect(grid().style.getPropertyValue("--mail-list-width")).toBe("236px");
  pointer("pointermove", 900, 2);
  expect(width()).toBe(236);
  expect(localStorage.getItem(key)).toBeNull();
  pointer("pointerup", 508);
  expect(localStorage.getItem(key)).toBe("236");
  pointer("pointerdown", 508);
  pointer("pointermove", 850);
  expect(width()).toBe(480);
  pointer("pointercancel", 850);
  pointer("pointermove", 400);
  expect(width()).toBe(480);
  expect(grid().dataset.dragging).toBe("false");
});

it("读取保存宽度，方向键和 Home/End 调整，双击恢复响应式默认值", () => {
  localStorage.setItem(key, "260");
  act(() => root.render(<Harness />));
  expect(width()).toBe(260);
  press("ArrowLeft");
  expect(width()).toBe(252);
  press("ArrowRight", true);
  expect(width()).toBe(284);
  press("Home");
  expect(width()).toBe(220);
  press("End");
  expect(localStorage.getItem(key)).toBe("480");
  dispatch(new MouseEvent("dblclick", { bubbles: true }));
  expect(localStorage.getItem(key)).toBeNull();
  expect(width()).toBe(328);
  stage.current.style.setProperty("--mail-list-width", "404px");
  act(() => measure());
  expect(width()).toBe(404);
});

it("停靠 AI 时保留阅读区和列距，窗口放宽后恢复用户偏好", () => {
  localStorage.setItem(key, "465");
  stageWidth = 1428;
  act(() => root.render(<Harness aiOpen />));
  expect(handle().getAttribute("aria-valuemax")).toBe("436");
  expect(width()).toBe(436);
  expect(grid().dataset.ai).toBe("280");
  expect(localStorage.getItem(key)).toBe("465");
  stageWidth = 1600;
  act(() => measure());
  expect(width()).toBe(465);
  expect(grid().dataset.ai).toBe("336");
  stageWidth = 860;
  act(() => root.render(<Harness />));
  act(() => measure());
  expect(width()).toBe(292);
});

it("拖动中切换列表后退出调宽状态并保存最后宽度", () => {
  act(() => root.render(<Harness />));
  pointer("pointerdown", 600);
  pointer("pointermove", 400);
  act(() => root.render(<Harness visible={false} />));
  expect(grid().dataset.dragging).toBe("false");
  expect(localStorage.getItem(key)).toBe("220");
});
