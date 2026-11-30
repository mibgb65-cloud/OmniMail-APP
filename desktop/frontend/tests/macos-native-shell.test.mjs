import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const frontendDir = path.resolve(here, "..");
const desktopDir = path.resolve(frontendDir, "..");
const stylesDir = path.join(frontendDir, "src", "styles");

function readStyle(name) {
  return readFileSync(path.join(stylesDir, name), "utf8");
}

function readDesktop(name) {
  return readFileSync(path.join(desktopDir, name), "utf8");
}

/** 读取 PNG 头部，返回 { width, height, colorType } */
function readPngHeader(buffer) {
  assert.equal(
    buffer.subarray(1, 4).toString("ascii"),
    "PNG",
    "Dock 图标必须是 PNG 文件",
  );
  return {
    width: buffer.readUInt32BE(16),
    height: buffer.readUInt32BE(20),
    colorType: buffer.readUInt8(25),
  };
}

test("macOS 外观只在 darwin 平台生效，不影响 Windows 布局", () => {
  const css = readStyle("macos.css");
  const withoutComments = css.replace(/\/\*[\s\S]*?\*\//g, "");

  // 每条规则的选择器都必须以 html[data-platform="darwin"] 打头
  const selectors = [
    ...withoutComments.matchAll(/(^|\})\s*([^{}]+?)\s*\{/g),
  ].map((m) => m[2].trim());
  assert.ok(
    selectors.length >= 5,
    "macOS 样式应至少覆盖外壳、顶栏、面板等规则",
  );
  for (const selector of selectors) {
    for (const line of selector.split(",").map((s) => s.trim())) {
      if (!line) continue;
      assert.ok(
        line.startsWith('html[data-platform="darwin"]'),
        `macOS 样式必须以 html[data-platform="darwin"] 限定，实际为 ${line}`,
      );
    }
  }

  // 顶栏负边距撑满窗口宽度，红绿灯安全区沿用 topbar.css 的 --topbar-mac-inset
  assert.match(withoutComments, /\.topbar\s*\{[^}]*margin:\s*0 -10px/);
  assert.match(
    withoutComments,
    /padding-left:\s*calc\(var\(--topbar-mac-inset, 76px\) \+ 10px\)/,
  );
});

test("主视图切换动效统一到 layout.css，避免同名选择器互相覆盖", () => {
  const tokens = readStyle("tokens.css");
  assert.match(tokens, /--dur-route-exit:\s*120ms/);
  assert.match(tokens, /--dur-route-enter:\s*320ms/);

  const layout = readStyle("layout.css");
  assert.match(
    layout,
    /\.route-main-stage\[data-dir="fwd"\][\s\S]*?animation:\s*omni-route-in var\(--dur-route-enter\)/,
  );
  assert.match(
    layout,
    /\.route-exit-layer\s*\{[^}]*animation:\s*omni-route-out var\(--dur-route-exit\)/,
  );

  // 只能有一处为 .route-exit-layer 指定 animation，否则后来的样式会把退场动画降级为纯淡出
  // （motion-theme.css 只在 prefers-reduced-motion 下调 animation-duration，属于允许的覆盖）
  const duplicated = readdirSync(stylesDir)
    .filter((name) => name.endsWith(".css"))
    .filter((name) => {
      const body = readFileSync(path.join(stylesDir, name), "utf8").replace(
        /\/\*[\s\S]*?\*\//g,
        "",
      );
      return /\.route-exit-layer\s*\{[^}]*animation:\s/.test(body);
    });
  assert.deepEqual(duplicated, ["layout.css"]);

  // omni-route-back 已被 omni-route-out 取代，不应残留死代码
  const keyframes = readStyle("keyframes.css");
  assert.ok(!keyframes.includes("@keyframes omni-route-back"));
  assert.ok(keyframes.includes("@keyframes omni-route-in"));
  assert.ok(keyframes.includes("@keyframes omni-route-out"));
});

test("视图切换时长从 CSS 变量读取，样式与脚本不会走偏", () => {
  const slot = readFileSync(
    path.join(
      frontendDir,
      "src",
      "components",
      "shell",
      "WorkspaceStageSlot.tsx",
    ),
    "utf8",
  );
  assert.match(slot, /const ROUTE_EXIT_FALLBACK_MS = 120;/);
  assert.match(slot, /readMsVar\("--dur-route-exit", ROUTE_EXIT_FALLBACK_MS\)/);
  assert.match(slot, /className="route-exit-layer"/);
});

test("Dock 图标使用带留白的 macOS 专用图稿", () => {
  const macIcon = readPngHeader(
    readFileSync(path.join(desktopDir, "build", "darwin", "appicon.png")),
  );
  assert.equal(macIcon.width, 1024);
  assert.equal(macIcon.height, 1024);
  assert.equal(
    macIcon.colorType,
    6,
    "Dock 图标需要 RGBA 透明通道来保留四周留白",
  );

  const darwinIcon = readDesktop(path.join("app_icon_darwin.go"));
  assert.match(darwinIcon, /\/\/go:embed build\/darwin\/appicon\.png/);
  assert.match(
    darwinIcon,
    /func appIconForPlatform\(\) \[\]byte \{\s*return macAppIconPNG/,
  );

  const otherIcon = readDesktop(path.join("app_icon_other.go"));
  assert.match(otherIcon, /\/\/go:build !darwin/);
  assert.match(otherIcon, /return embeddedAppIconPNG/);

  const startup = readDesktop("instance_startup.go");
  assert.match(startup, /Icon:\s*appIconForPlatform\(\)/);

  const pkg = readDesktop(path.join("build", "darwin", "package-darwin.sh"));
  assert.match(pkg, /ICON_SRC="\$DESKTOP_DIR\/build\/darwin\/appicon\.png"/);
});

test("macOS 主窗口使用原生标题栏与红绿灯，且保持不透明页面", () => {
  // 外壳参数集中在无平台后缀的 window_chrome.go，Windows / Linux 的 go test 也能校验
  const chrome = readDesktop("window_chrome.go");
  assert.match(chrome, /opts\.Frameless = false/);
  assert.match(chrome, /opts\.Mac\.TitleBar = application\.MacTitleBarHidden/);
  assert.match(
    chrome,
    /opts\.Mac\.InvisibleTitleBarHeight = macTitleDragRegionHeight/,
  );
  // 启用窗口级玻璃会让 Wails 把 WKWebView 挂进 NSGlassEffectView 并重设图层，
  // 文字会被按位图放大而发虚，因此这里不允许设置任何材质。
  assert.ok(!/MacBackdropLiquidGlass|MacLiquidGlass\{/.test(chrome));
  assert.match(chrome, /const macTitleDragRegionHeight = 30/);
  assert.match(
    chrome,
    /func applyMacWindowChrome\(opts \*application\.WebviewWindowOptions\)/,
  );

  const state = readDesktop("window_state.go");
  assert.match(state, /if isMac \{\s*applyMacWindowChrome\(&opts\)/);

  // 外壳单测必须跨平台：不能带 //go:build darwin，否则 Windows CI 跑不到
  const chromeTest = readDesktop("window_chrome_test.go");
  assert.ok(!/\/\/go:build darwin/.test(chromeTest));
  assert.match(
    chromeTest,
    /mainWindowOptionsForOS\("darwin", WindowGeometryState\{Width: 1280, Height: 760\}/,
  );
  assert.match(chromeTest, /mainWindowOptionsForOS\("windows"/);
});
