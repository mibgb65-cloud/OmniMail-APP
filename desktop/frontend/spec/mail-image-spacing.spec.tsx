import { afterEach, beforeEach, expect, it } from "vitest";
import { attachMailImageSpacing } from "../src/components/mail/reader/safeMailHtmlImageLayout";

let cleanup: () => void;
beforeEach(() => {
  document.body.innerHTML = "";
});
afterEach(() => {
  cleanup?.();
});
function setup(html: string) {
  const host = document.createElement("div");
  document.body.append(host);
  host.innerHTML = html;
  for (const image of host.querySelectorAll("img")) {
    Object.defineProperties(image, {
      naturalWidth: { value: 600, configurable: true },
      naturalHeight: { value: 750, configurable: true },
    });
  }
  cleanup = attachMailImageSpacing(host);
  return host;
}

it("零边距段落中的嵌套大图由独立容器提供间距，原图和源属性保留", () => {
  const host = setup(
    '<p id="image-block" style="margin:0;padding:0"><span><img width="580" height="725" src="data:image/png;base64,AA=="></span></p>',
  );
  const image = host.querySelector("img")!;
  expect(image.parentElement?.className).toBe("omnimail-content-image");
  expect(image.closest("p")?.hasAttribute("data-omnimail-image-block")).toBe(
    true,
  );
  expect(image.width).toBe(580);
  expect(image.getAttribute("src")).toBe("data:image/png;base64,AA==");
  cleanup();
  expect(image.parentElement?.tagName).toBe("SPAN");
  expect(image.parentElement?.className).toBe("");
  expect(host.querySelector(".omnimail-content-image")).toBeNull();
});

it("表格内图片、链接图片与小尺寸签名保留原有排版", () => {
  const host = setup(
    '<table><tr><td><img width="580" height="725"></td></tr></table><a href="https://example.com"><img width="580" height="725"></a><p><img width="90" height="60"></p>',
  );
  expect(host.querySelector(".omnimail-content-image")).toBeNull();
});

it("迟到的图片加载只增强一次，卸载后可安全重新挂载", () => {
  const host = document.createElement("div");
  document.body.append(host);
  host.innerHTML = '<div><span><img width="580" height="725"></span></div>';
  cleanup = attachMailImageSpacing(host);
  const image = host.querySelector("img")!;
  Object.defineProperties(image, {
    naturalWidth: { value: 600 },
    naturalHeight: { value: 750 },
  });
  image.dispatchEvent(new Event("load"));
  image.dispatchEvent(new Event("load"));
  expect(host.querySelectorAll(".omnimail-content-image")).toHaveLength(1);
  cleanup();
  cleanup = attachMailImageSpacing(host);
  expect(host.querySelectorAll(".omnimail-content-image")).toHaveLength(1);
});

it("响应式图片保持 picture 与 source 结构及图片身份", () => {
  const host = setup(
    '<p><picture><source srcset="data:image/png;base64,AA=="><img width="580" height="725"></picture></p>',
  );
  const picture = host.querySelector("picture")!;
  const image = host.querySelector("img")!;
  expect(picture.parentElement?.className).toBe("omnimail-content-image");
  expect(image.parentElement).toBe(picture);
  expect(picture.querySelector("source")?.getAttribute("srcset")).toBe(
    "data:image/png;base64,AA==",
  );
  cleanup();
  expect(picture.parentElement?.tagName).toBe("P");
  expect(host.querySelector("img")).toBe(image);
});
