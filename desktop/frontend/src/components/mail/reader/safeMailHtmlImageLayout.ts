import { isHiddenOrTrackingPixel } from "./trackingPixelGuard";

// 使用应用自己的容器承载留白，邮件中的零边距和嵌套 span 不再压掉间距。
export function attachMailImageSpacing(root: ShadowRoot | HTMLElement) {
  const wrappers = new Map<
    HTMLImageElement,
    { wrapper: HTMLSpanElement; content: HTMLElement }
  >();
  const paragraphs = new Set<HTMLElement>();
  const decorate = (image: HTMLImageElement) => {
    if (
      wrappers.has(image) ||
      image.closest("table,a") ||
      isHiddenOrTrackingPixel(image) ||
      image.naturalWidth < 240 ||
      image.naturalHeight < 160 ||
      image.width < 160 ||
      image.height < 100
    )
      return;
    const paragraph = image.closest("p");
    if (
      paragraph &&
      !paragraph.textContent?.trim() &&
      paragraph.querySelectorAll("img").length === 1
    ) {
      paragraph.setAttribute("data-omnimail-image-block", "");
      paragraphs.add(paragraph);
    }
    const wrapper = image.ownerDocument.createElement("span");
    wrapper.className = "omnimail-content-image";
    const content =
      image.parentElement?.tagName === "PICTURE" ? image.parentElement : image;
    content.before(wrapper);
    wrapper.append(content);
    wrappers.set(image, { wrapper, content });
  };
  root.querySelectorAll<HTMLImageElement>("img").forEach(decorate);
  const onLoad = (event: Event) => {
    if (event.target instanceof HTMLImageElement) decorate(event.target);
  };
  root.addEventListener("load", onLoad, true);
  return () => {
    root.removeEventListener("load", onLoad, true);
    wrappers.forEach(({ wrapper, content }) => {
      if (content.parentElement === wrapper) wrapper.replaceWith(content);
    });
    paragraphs.forEach((paragraph) =>
      paragraph.removeAttribute("data-omnimail-image-block"),
    );
  };
}
