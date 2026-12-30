import { act, createContext, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../i18n";
import { DESKTOP_FILES_DROPPED_EVENT } from "../../services/fileDropEvents";
import type { AgentOmniUpload } from "../../types/agent";
import type { ReferenceOption } from "./references/targets";
import { useAgentComposerDrop } from "./useAgentComposerDrop";
import { AgentComposerDropOverlay } from "./AgentComposerDropOverlay";
import { useOmniUploads } from "./omni/useOmniUploads";

const TestCtx = createContext<unknown>(null);
const mocks = vi.hoisted(() => ({ stage: vi.fn() }));
let added: ReferenceOption[] = [];

vi.mock("../../services/backendClient", () => ({
  agentApi: {
    pickOmniUploads: vi.fn(),
    pickOmniImages: vi.fn(),
    stageOmniUploads: mocks.stage,
  },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));
vi.mock("../../state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function DropSurface({ disabled = false }: { disabled?: boolean }) {
  const uploads = useOmniUploads();
  const drop = useAgentComposerDrop(uploads, disabled);
  return (
    <div data-testid="drop-zone" {...drop.dropZoneProps}>
      <AgentComposerDropOverlay visible={drop.dragging} />
      {drop.dragging ? "dragging" : "idle"}
    </div>
  );
}

function Harness({ disabled = false }: { disabled?: boolean }) {
  const references = {
    selected: [] as ReferenceOption[],
    add: (item: ReferenceOption) => {
      references.selected.push(item);
      added.push(item);
      return true;
    },
  };
  return (
    <TestCtx.Provider
      value={{
        agentStore: { references },
        toastStore: { pushToast: vi.fn() },
      }}
    >
      <DropSurface disabled={disabled} />
    </TestCtx.Provider>
  );
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  added = [];
  setCurrentLanguage("zh-CN");
  Object.defineProperty(document, "elementFromPoint", {
    configurable: true,
    value: () => null,
  });
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("拖入文件到智能体输入框后暂存上传并加入引用", async () => {
  const upload: AgentOmniUpload = {
    id: "0123456789abcdef0123456789abcdef",
    name: "拖入截图.png",
    sizeBytes: 1024,
    sizeText: "1 KB",
    mimeType: "image/png",
    isImage: true,
  };
  mocks.stage.mockResolvedValue([upload]);
  await act(async () => root.render(<Harness />));
  const zone = document.querySelector<HTMLElement>(
    "[data-testid='drop-zone']",
  )!;
  expect(zone.getAttribute("data-file-drop-target")).toBe("agent-composer");
  expect(zone.classList.contains("agent-composer-box")).toBe(true);

  await act(async () => {
    window.dispatchEvent(
      new CustomEvent(DESKTOP_FILES_DROPPED_EVENT, {
        detail: {
          target: "agent-composer",
          shiftKey: false,
          files: [
            {
              path: "C:\\tmp\\拖入截图.png",
              name: "拖入截图.png",
              sizeBytes: 1024,
              sizeText: "1 KB",
              mimeType: "image/png",
            },
          ],
        },
      }),
    );
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
  expect(mocks.stage).toHaveBeenCalledWith(["C:\\tmp\\拖入截图.png"]);
  expect(added).toEqual([
    expect.objectContaining({
      kind: "upload",
      id: upload.id,
      label: "拖入截图.png",
      mimeType: "image/png",
    }),
  ]);
});

it("拖拽悬停时显示高亮提示，禁用时不接收拖入", async () => {
  await act(async () => root.render(<Harness />));
  const zone = document.querySelector<HTMLElement>(
    "[data-testid='drop-zone']",
  )!;
  const dragEnter = new Event("dragenter", { bubbles: true, cancelable: true });
  Object.defineProperty(dragEnter, "dataTransfer", {
    value: { types: ["Files"], dropEffect: "none" },
  });
  await act(async () => {
    zone.dispatchEvent(dragEnter);
  });
  expect(zone.classList.contains("is-drag-over")).toBe(true);
  expect(zone.textContent).toContain("松开");

  await act(async () => root.render(<Harness disabled />));
  const disabledZone = document.querySelector<HTMLElement>(
    "[data-testid='drop-zone']",
  )!;
  await act(async () => {
    window.dispatchEvent(
      new CustomEvent(DESKTOP_FILES_DROPPED_EVENT, {
        detail: {
          target: "agent-composer",
          shiftKey: false,
          files: [
            {
              path: "C:\\tmp\\忽略.png",
              name: "忽略.png",
              sizeBytes: 10,
              sizeText: "10 B",
              mimeType: "image/png",
            },
          ],
        },
      }),
    );
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
  expect(disabledZone.classList.contains("is-drag-over")).toBe(false);
  expect(mocks.stage).not.toHaveBeenCalled();
});
