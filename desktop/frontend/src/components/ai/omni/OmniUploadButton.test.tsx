import { act, createContext, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../../i18n";
import type { AgentOmniUpload } from "../../../types/agent";
import type { ReferenceOption } from "../references/targets";
import { OmniUploadButton } from "./OmniUploadButton";

const TestCtx = createContext<unknown>(null);
const mocks = vi.hoisted(() => ({
  pick: vi.fn(),
  pickImages: vi.fn(),
}));
let added: ReferenceOption[] = [];

vi.mock("../../../services/backendClient", () => ({
  agentApi: {
    pickOmniUploads: mocks.pick,
    pickOmniImages: mocks.pickImages,
    stageOmniUploads: vi.fn(),
  },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));
vi.mock("../../../state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function Harness({
  initial = [] as ReferenceOption[],
  kind,
}: {
  initial?: ReferenceOption[];
  kind?: "file" | "image";
}) {
  const selected: ReferenceOption[] = [...initial];
  const references = {
    selected,
    add: (item: ReferenceOption) => {
      references.selected.push(item);
      added.push(item);
      return true;
    },
  };
  const pushToast = vi.fn();
  return (
    <TestCtx.Provider
      value={{ agentStore: { references }, toastStore: { pushToast } }}
    >
      <OmniUploadButton kind={kind} />
    </TestCtx.Provider>
  );
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  added = [];
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("选择本地文件后加入本轮参考资料", async () => {
  const upload: AgentOmniUpload = {
    id: "0123456789abcdef0123456789abcdef",
    name: "报价单.pdf",
    sizeBytes: 2048,
    sizeText: "2 KB",
    mimeType: "application/pdf",
    isImage: false,
  };
  mocks.pick.mockResolvedValue([upload]);
  await act(async () => root.render(<Harness />));
  const button =
    document.querySelector<HTMLButtonElement>(".agent-upload-btn")!;
  expect(button.getAttribute("aria-label")).toBe("上传文件或图片");
  await act(async () => {
    button.click();
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
  expect(mocks.pick).toHaveBeenCalledTimes(1);
  expect(button.disabled).toBe(false);
  expect(added).toEqual([
    expect.objectContaining({
      kind: "upload",
      id: upload.id,
      label: "报价单.pdf",
    }),
  ]);
});

it("图片按钮只打开图片选择并加入图片预览引用", async () => {
  const upload: AgentOmniUpload = {
    id: "fedcba9876543210fedcba9876543210",
    name: "现场截图.png",
    sizeBytes: 4096,
    sizeText: "4 KB",
    mimeType: "image/png",
    isImage: true,
  };
  mocks.pickImages.mockResolvedValue([upload]);
  await act(async () => root.render(<Harness kind="image" />));
  const button = document.querySelector<HTMLButtonElement>(
    ".agent-upload-btn-image",
  )!;
  expect(button.getAttribute("aria-label")).toBe("上传图片");
  await act(async () => {
    button.click();
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
  expect(mocks.pickImages).toHaveBeenCalledTimes(1);
  expect(mocks.pick).not.toHaveBeenCalled();
  expect(added).toEqual([
    expect.objectContaining({
      kind: "upload",
      id: upload.id,
      label: "现场截图.png",
      mimeType: "image/png",
    }),
  ]);
});
