import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { ImageLightboxTopbar } from "../src/components/overlays/lightbox/ImageLightboxTopbar";
import { useLightboxGalleryState } from "../src/components/overlays/lightbox/useLightboxGalleryState";

it("切图后重试状态独立，返回失败图片可重新加载并播报序号", async () => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  const host = document.createElement("div");
  const root = createRoot(host);
  const items = [
    { id: "a", name: "附件中的文件名.png", src: "/a?size=full" },
    { id: "b", name: "B.png", src: "/b" },
  ];
  let gallery: ReturnType<typeof useLightboxGalleryState>;
  function Harness() {
    gallery = useLightboxGalleryState(items, 0, () => {});
    return (
      <ImageLightboxTopbar
        name={gallery.current!.name}
        indexPill={String(gallery.index + 1)}
        onClose={() => {}}
      />
    );
  }
  try {
    await act(async () => root.render(<Harness />));
    const state = () => gallery;
    await act(async () => state().markCurrentFailed());
    expect(state().isFailed).toBe(true);
    await act(async () => state().goTo(1));
    await act(async () => state().goTo(0));
    expect(state().isFailed).toBe(false);
    expect(
      host.querySelector(".lightbox-filename")?.getAttribute("title"),
    ).toBe(items[0]!.name);
    await act(async () => state().markCurrentFailed());
    await act(async () => state().retryCurrent());
    expect(state().imgSrc).toBe("/a?size=full&lb=1");
    await act(async () => state().goTo(0));
    expect(state().imgSrc).toBe("/a?size=full&lb=1");
    await act(async () => state().goTo(1));
    expect(state().imgSrc).toBe("/b");
    expect(host.querySelector('[aria-live="polite"]')?.textContent).toBe("2");
  } finally {
    await act(async () => root.unmount());
    vi.unstubAllGlobals();
  }
});
