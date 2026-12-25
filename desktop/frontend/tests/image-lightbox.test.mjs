import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const rootDir = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);

test("图片灯箱仅展示原图和常用操作，保留切图、缩放与退场动画", () => {
  const topbarSrc = readFileSync(
    path.join(
      rootDir,
      "src/components/overlays/lightbox/ImageLightboxTopbar.tsx",
    ),
    "utf8",
  );
  const modalSrc = readFileSync(
    path.join(
      rootDir,
      "src/components/overlays/lightbox/ImageLightboxModal.tsx",
    ),
    "utf8",
  );
  const routerSrc = readFileSync(
    path.join(rootDir, "src/components/overlays/OverlayRouter.tsx"),
    "utf8",
  );
  const motionCss = readFileSync(
    path.join(rootDir, "src/styles/image-lightbox-motion.css"),
    "utf8",
  );

  assert.doesNotMatch(
    topbarSrc,
    /lightbox-surface-switcher|onSelectSurface|saveAsBtn|onSave/,
  );
  assert.doesNotMatch(
    modalSrc,
    /lightbox-media-carrier|lightbox-media-mat|data-canvas-tone|data-mat|autoHint/,
  );
  assert.match(modalSrc, /<img\s[^>]*style=\{\{ transform: imgTransform \}\}/);
  assert.match(modalSrc, /className="lightbox-stage-frame"/);
  assert.match(modalSrc, /onWheel=\{vp.handleWheel\}/);
  assert.match(motionCss, /\.lightbox-stage-frame\s*\{[\s\S]*?220ms/);
  assert.match(motionCss, /\[data-closing="true"\]\s*\.lightbox-stage-frame/);

  // OverlayRouter 保持 >= 180ms 退场延时并向 Lightbox 传递 data-closing="true"
  assert.match(routerSrc, /OVERLAY_EXIT_MS\s*=\s*180/);
  assert.match(routerSrc, /useValuePresence\(active,\s*OVERLAY_EXIT_MS\)/);
  assert.match(routerSrc, /data-closing=\{closing \? "true" : "false"\}/);
  assert.match(routerSrc, /closing=\{closing\}/);
});
