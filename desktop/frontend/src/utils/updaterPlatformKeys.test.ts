import assert from "node:assert/strict";
import { test } from "node:test";
import {
  buildFallbackInstallerAssetName,
  resolveLinuxPackageKind,
  resolveUpdaterPlatformCopy,
} from "./updaterPlatformKeys.ts";

test("resolveLinuxPackageKind 优先按资产后缀推断并回退构建包类型与 AppImage", () => {
  assert.equal(
    resolveLinuxPackageKind("deb", "/tmp/OmniMail-linux-amd64-v0.2.0.AppImage"),
    "appimage",
  );
  assert.equal(
    resolveLinuxPackageKind(
      "appimage",
      "OmniMail-linux-amd64-v0.2.0.pkg.tar.zst",
    ),
    "archlinux",
  );
  assert.equal(
    resolveLinuxPackageKind("archlinux", "OmniMail-linux-arm64-v0.2.0.deb"),
    "deb",
  );
  assert.equal(resolveLinuxPackageKind("archlinux", ""), "archlinux");
  assert.equal(resolveLinuxPackageKind("deb", ""), "deb");
  assert.equal(resolveLinuxPackageKind("", ""), "appimage");
});

test("resolveUpdaterPlatformCopy 在 Linux 三种包形态下返回对应升级指引键值", () => {
  const debCopy = resolveUpdaterPlatformCopy("linux", "deb");
  assert.equal(debCopy.isLinux, true);
  assert.equal(debCopy.supportsSilentInstall, false);
  assert.equal(debCopy.readyBtnKey, "updater.linuxOpenDebBtn");
  assert.equal(debCopy.toastReadyTitleKey, "updater.linuxToastReadyTitle");
  assert.equal(Boolean(debCopy.hideSecondaryFolderBtn), false);

  const archCopy = resolveUpdaterPlatformCopy("linux", "archlinux");
  assert.equal(archCopy.readyBtnKey, "updater.linuxArchOpenBtn");
  assert.equal(archCopy.toastReadyTitleKey, "updater.linuxArchToastReadyTitle");
  assert.equal(archCopy.hideSecondaryFolderBtn, true);

  const appImgCopy = resolveUpdaterPlatformCopy("linux", "appimage");
  assert.equal(appImgCopy.readyBtnKey, "updater.linuxAppImageOpenBtn");
  assert.equal(
    appImgCopy.toastReadyTitleKey,
    "updater.linuxAppImageToastReadyTitle",
  );
  assert.equal(appImgCopy.hideSecondaryFolderBtn, true);
});

test("buildFallbackInstallerAssetName 按平台、架构与 Linux 包形态生成标准文件名", () => {
  assert.equal(
    buildFallbackInstallerAssetName("v0.2.0", "windows", "amd64"),
    "OmniMail-windows-Setup-v0.2.0.exe",
  );
  assert.equal(
    buildFallbackInstallerAssetName("v0.2.0", "darwin", "arm64"),
    "OmniMail-macos-universal-v0.2.0.dmg",
  );
  assert.equal(
    buildFallbackInstallerAssetName("v0.2.0.beta.5", "linux", "amd64", "deb"),
    "OmniMail-linux-amd64-v0.2.0.beta.5.deb",
  );
  assert.equal(
    buildFallbackInstallerAssetName(
      "v0.2.0.beta.5",
      "linux",
      "arm64",
      "archlinux",
    ),
    "OmniMail-linux-arm64-v0.2.0.beta.5.pkg.tar.zst",
  );
  assert.equal(
    buildFallbackInstallerAssetName("v0.2.0.beta.5", "linux", "amd64"),
    "OmniMail-linux-amd64-v0.2.0.beta.5.AppImage",
  );
});
