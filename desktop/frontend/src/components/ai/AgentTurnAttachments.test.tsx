import { act, createContext, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../i18n";
import type { AgentTurn } from "../../types/agent";
import { AgentTurnList } from "./AgentTurnList";

const TestCtx = createContext<unknown>(null);
const setOverlay = vi.fn();

vi.mock("../../state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

const userTurn: AgentTurn = {
  id: "u1",
  sessionId: "s1",
  role: "user",
  content: "图片里有什么内容",
  attachments: [
    {
      id: "a".repeat(32),
      name: "报价截图.png",
      mimeType: "image/png",
      isImage: true,
    },
    {
      id: "b".repeat(32),
      name: "现场照片.jpg",
      mimeType: "image/jpeg",
      isImage: true,
    },
    {
      id: "c".repeat(32),
      name: "清单.pdf",
      mimeType: "application/pdf",
      isImage: false,
    },
  ],
  toolTraces: [],
  status: "completed",
  createdAt: 1,
};

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("用户消息展示上传图片、文件并支持灯箱切换", async () => {
  await act(async () =>
    root.render(
      <TestCtx.Provider value={{ workspace: { setOverlay } }}>
        <AgentTurnList
          turns={[userTurn]}
          onOpenDraft={vi.fn()}
          onFocusApproval={vi.fn()}
        />
      </TestCtx.Provider>,
    ),
  );
  const bubble = document.querySelector(".agent-user-bubble")!;
  expect(bubble.textContent).toContain("图片里有什么内容");
  expect(bubble.textContent).toContain("清单.pdf");
  const openButtons = bubble.querySelectorAll<HTMLButtonElement>(
    ".agent-upload-thumb-open",
  );
  expect(openButtons).toHaveLength(2);
  expect(openButtons[0].getAttribute("aria-label")).toBe(
    "预览图片 报价截图.png",
  );
  expect(openButtons[1].querySelector("img")?.getAttribute("src")).toBe(
    "/omnimail-upload/" + "b".repeat(32),
  );

  await act(async () => openButtons[1].click());
  expect(setOverlay).toHaveBeenCalledWith({
    type: "image-lightbox",
    images: [
      {
        id: "upload-" + "a".repeat(32),
        src: "/omnimail-upload/" + "a".repeat(32),
        name: "报价截图.png",
        sourceLabel: "上传的图片",
      },
      {
        id: "upload-" + "b".repeat(32),
        src: "/omnimail-upload/" + "b".repeat(32),
        name: "现场照片.jpg",
        sourceLabel: "上传的图片",
      },
    ],
    initialIndex: 1,
  });
});
