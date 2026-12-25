#!/usr/bin/env bash
# 由 package-linux.sh 加载，提供 DEB / Arch Linux / AppImage 构建实现。

APPIMAGE_RUNTIME_TAG="20251108"
APPIMAGE_RT_X86_64_SHA256="2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d"
APPIMAGE_RT_AARCH64_SHA256="00cbdfcf917cc6c0ff6d3347d59e0ca1f7f45a6df1a428a0d6d8a78664d87444"

compute_sha256_hex() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print tolower($1)}'
  else
    shasum -a 256 "$1" | awk '{print tolower($1)}'
  fi
}

record_package_checksum() {
  local out_file="$1"
  local file_name sha_hex
  file_name="$(basename "$out_file")"
  sha_hex="$(compute_sha256_hex "$out_file")"
  if [[ -f "$SUMS_FILE" ]]; then
    grep -v " ${file_name}\$" "$SUMS_FILE" > "${SUMS_FILE}.tmp" || true
    mv "${SUMS_FILE}.tmp" "$SUMS_FILE"
  fi
  printf '%s  %s\n' "$sha_hex" "$file_name" >> "$SUMS_FILE"
}

build_deb_package() {
  local arch="$1" bin_host="$2" nfpm_cfg="$WORK_DIR/nfpm-deb-${1}.yaml"
  cat > "$nfpm_cfg" <<EOF
name: "omnimail"
arch: "${arch}"
platform: "linux"
version: "${BASE_VER}"
version_schema: "none"
prerelease: "${PRERELEASE}"
section: "mail"
priority: "optional"
maintainer: "OmniMail Maintainers <https://github.com/${RELEASE_REPO}>"
description: |
  Local-first multi-account desktop email workspace
  OmniMail is an open-source, zero-cloud, local-first multi-account desktop
  email client built with pure Go and Wails v3.
homepage: "https://github.com/${RELEASE_REPO}"
license: "AGPL-3.0-only"
disable_globbing: true
depends:
  - "libgtk-3-0"
  - "libwebkit2gtk-4.1-0 | libwebkit2gtk-4.0-37"
recommends:
  - "libayatana-appindicator3-1 | libappindicator3-1"
  - "xdg-utils"
  - "libnotify-bin"
  - "gnome-keyring | kwalletmanager"
scripts:
  postinstall: "${HOOK_HOST}"
  postremove: "${HOOK_HOST}"
contents:
  - src: "${bin_host}"
    dst: "/usr/bin/omnimail"
    file_info: { mode: 0755 }
  - src: "${SYS_DESKTOP_HOST}"
    dst: "/usr/share/applications/com.omnimail.desktop.client.desktop"
    file_info: { mode: 0644 }
  - src: "${ICON_HOST}"
    dst: "/usr/share/icons/hicolor/512x512/apps/com.omnimail.desktop.client.png"
    file_info: { mode: 0644 }
  - src: "${LICENSE_HOST}"
    dst: "/usr/share/doc/omnimail/copyright"
    file_info: { mode: 0644 }
EOF
  local pkg_base="OmniMail-linux-${arch}-${PKG_VER}"
  local deb_out="$RELEASE_DIR/${pkg_base}.deb"
  rm -f "$deb_out"
  wails3 tool package -format deb -name "$pkg_base" -config "$(to_host_path "$nfpm_cfg")" -out "$OUT_DIR_HOST"
  test -s "$deb_out"
  record_package_checksum "$deb_out"
  echo "==> Linux DEB 构建成功 [$VERSION | $CHANNEL | arch: $arch] -> $deb_out"
}

build_archlinux_package() {
  local arch="$1" bin_host="$2" nfpm_cfg="$WORK_DIR/nfpm-arch-${1}.yaml"
  cat > "$nfpm_cfg" <<EOF
name: "omnimail"
arch: "${arch}"
platform: "linux"
version: "${ARCH_PKGVER}"
version_schema: "none"
maintainer: "OmniMail Maintainers <https://github.com/${RELEASE_REPO}>"
description: "Local-first multi-account desktop email workspace"
homepage: "https://github.com/${RELEASE_REPO}"
license: "AGPL-3.0-only"
disable_globbing: true
depends:
  - "gtk3"
  - "webkit2gtk-4.1"
archlinux:
  packager: "OmniMail Maintainers <https://github.com/${RELEASE_REPO}>"
scripts:
  postinstall: "${HOOK_HOST}"
  postremove: "${HOOK_HOST}"
contents:
  - src: "${bin_host}"
    dst: "/usr/bin/omnimail"
    file_info: { mode: 0755 }
  - src: "${SYS_DESKTOP_HOST}"
    dst: "/usr/share/applications/com.omnimail.desktop.client.desktop"
    file_info: { mode: 0644 }
  - src: "${ICON_HOST}"
    dst: "/usr/share/icons/hicolor/512x512/apps/com.omnimail.desktop.client.png"
    file_info: { mode: 0644 }
  - src: "${LICENSE_HOST}"
    dst: "/usr/share/licenses/omnimail/LICENSE"
    file_info: { mode: 0644 }
EOF
  local pkg_base="OmniMail-linux-${arch}-${PKG_VER}"
  local arch_out="$RELEASE_DIR/${pkg_base}.pkg.tar.zst"
  rm -f "$arch_out"
  wails3 tool package -format archlinux -name "$pkg_base" -config "$(to_host_path "$nfpm_cfg")" -out "$OUT_DIR_HOST"
  test -s "$arch_out"
  record_package_checksum "$arch_out"
  echo "==> Linux Arch 包构建成功 [$VERSION | $CHANNEL | arch: $arch] -> $arch_out"
}

ensure_appimage_runtime() {
  local arch="$1" rt_arch="x86_64" want_sha="$APPIMAGE_RT_X86_64_SHA256"
  if [[ "$arch" == "arm64" ]]; then
    rt_arch="aarch64"; want_sha="$APPIMAGE_RT_AARCH64_SHA256"
  fi
  local cache_dir="${OMNIMAIL_APPIMAGE_RUNTIME_CACHE:-${TMPDIR:-/tmp}/omnimail-appimage-runtime-${APPIMAGE_RUNTIME_TAG}}"
  mkdir -p "$cache_dir"
  local rt_file="$cache_dir/runtime-${rt_arch}"
  if [[ -s "$rt_file" ]] && [[ "$(compute_sha256_hex "$rt_file")" == "$want_sha" ]]; then
    printf '%s' "$rt_file"; return 0
  fi
  local url="https://github.com/AppImage/type2-runtime/releases/download/${APPIMAGE_RUNTIME_TAG}/runtime-${rt_arch}"
  curl -fsSL --retry 3 -o "${rt_file}.tmp" "$url"
  local got_sha
  got_sha="$(compute_sha256_hex "${rt_file}.tmp")"
  if [[ "$got_sha" != "$want_sha" ]]; then
    rm -f "${rt_file}.tmp"
    echo "AppImage runtime-${rt_arch} SHA-256 校验失败：期望 $want_sha，实际 $got_sha" >&2
    exit 1
  fi
  mv "${rt_file}.tmp" "$rt_file"
  chmod 0755 "$rt_file"
  printf '%s' "$rt_file"
}

build_appimage_package() {
  local arch="$1" bin_path="$2"
  local has_native_sqfs=0
  if command -v mksquashfs >/dev/null 2>&1; then
    has_native_sqfs=1
  elif [[ "${OS:-}" != "Windows_NT" ]] || ! command -v wsl.exe >/dev/null 2>&1; then
    echo "构建 AppImage 需要安装 squashfs-tools (mksquashfs)。" >&2; exit 1
  fi
  local rt_file appdir="$WORK_DIR/AppDir-${1}" sqfs_file="$WORK_DIR/omnimail-${1}.sqfs"
  rt_file="$(ensure_appimage_runtime "$arch")"
  rm -rf "$appdir" "$sqfs_file"
  mkdir -p "$appdir/usr/bin" "$appdir/usr/share/applications" \
    "$appdir/usr/share/icons/hicolor/512x512/apps" "$appdir/usr/share/licenses/omnimail"
  cp "$bin_path" "$appdir/usr/bin/omnimail"
  chmod 0755 "$appdir/usr/bin/omnimail"
  tr -d '\r' < "$SCRIPT_DIR/AppRun" > "$appdir/AppRun"
  chmod 0755 "$appdir/AppRun"
  cp "$APPIMAGE_DESKTOP_ENTRY" "$appdir/com.omnimail.desktop.client.desktop"
  cp "$APPIMAGE_DESKTOP_ENTRY" "$appdir/usr/share/applications/com.omnimail.desktop.client.desktop"
  cp "$DESKTOP_DIR/build/appicon.png" "$appdir/com.omnimail.desktop.client.png"
  cp "$DESKTOP_DIR/build/appicon.png" "$appdir/.DirIcon"
  cp "$DESKTOP_DIR/build/appicon.png" "$appdir/usr/share/icons/hicolor/512x512/apps/com.omnimail.desktop.client.png"
  cp "$REPO_ROOT/LICENSE" "$appdir/usr/share/licenses/omnimail/LICENSE"

  if (( has_native_sqfs == 1 )); then
    mksquashfs "$appdir" "$sqfs_file" -root-owned -noappend -comp zstd >/dev/null
  else
    local w_appdir w_sqfs
    w_appdir="$(cygpath -m "$appdir")"; w_sqfs="$(cygpath -m "$sqfs_file")"
    MSYS2_ARG_CONV_EXCL="*" wsl.exe -e bash -lc \
      'set -e; st="$(mktemp -d /tmp/omnimail-sqfs.XXXXXX)"; trap "rm -rf \"$st\"" EXIT; cp -r "$(wslpath -u "$1")/." "$st/"; find "$st" -type d -exec chmod 0755 {} +; find "$st" -type f -exec chmod 0644 {} +; chmod 0755 "$st/AppRun" "$st/usr/bin/omnimail"; mksquashfs "$st" "$(wslpath -u "$2")" -root-owned -noappend -comp zstd >/dev/null' \
      _ "$w_appdir" "$w_sqfs"
  fi
  local appimage_out="$RELEASE_DIR/OmniMail-linux-${arch}-${PKG_VER}.AppImage"
  rm -f "$appimage_out"
  cat "$rt_file" "$sqfs_file" > "$appimage_out"
  chmod 0755 "$appimage_out"
  test -s "$appimage_out"
  record_package_checksum "$appimage_out"
  echo "==> Linux AppImage 构建成功 [$VERSION | $CHANNEL | arch: $arch] -> $appimage_out"
}
