import { act, createContext, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../i18n";
import type { ReferenceOption } from "./references/targets";
import { AgentUploadImageThumbs } from "./AgentUploadImageThumbs";

const TestCtx = createContext<unknown>(null);
const setOverlay = vi.fn();

vi.mock("../../state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

const items: ReferenceOption[] = [
  {
    kind: "upload",
    id: "a".repeat(32),
    label: "报价截图.png",
    detail: "1 KB",
    mimeType: "image/png",
  },
  {
    kind: "upload",
    id: "b".repeat(32),
    label: "现场照片.jpg",
    detail: "2 KB",
    mimeType: "image/jpeg",
  },
];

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

it("渲染上传图片缩略图、打开全屏灯箱并支持移除", async () => {
  const onRemove = vi.fn();
  await act(async () =>
    root.render(
      <TestCtx.Provider value={{ workspace: { setOverlay } }}>
        <AgentUploadImageThumbs items={items} onRemove={onRemove} />
      </TestCtx.Provider>,
    ),
  );
  const openButtons = document.querySelectorAll<HTMLButtonElement>(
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

  const removeButton = document.querySelector<HTMLButtonElement>(
    ".agent-upload-thumb-remove",
  )!;
  expect(removeButton.getAttribute("aria-label")).toBe("移除 报价截图.png");
  await act(async () => removeButton.click());
  expect(onRemove).toHaveBeenCalledWith(items[0]);
});
