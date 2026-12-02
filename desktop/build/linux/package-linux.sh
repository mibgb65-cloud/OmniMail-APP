#!/usr/bin/env bash
set -euo pipefail

VERSION="v0.0.1"
RELEASE_REPO="mibgb65-cloud/OmniMail-APP"
TARGET_ARCH="all"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version|-v) VERSION="${2:-}"; shift 2 ;;
    --repo|-r) RELEASE_REPO="${2:-}"; shift 2 ;;
    --arch|-a) TARGET_ARCH="${2:-}"; shift 2 ;;
    *) echo "未知参数: $1" >&2; exit 1 ;;
  esac
done

VERSION="$(printf '%s' "$VERSION" | xargs)"
STABLE_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
BETA_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)[.-]beta\.([1-9][0-9]*)$'
ALPHA_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)[.-]alpha\.([1-9][0-9]*)$'

if [[ "$VERSION" =~ $STABLE_RE ]]; then
  CHANNEL="stable"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="0"
  PKG_VER="v${MAJ}.${MIN}.${PAT}"; BASE_VER="${MAJ}.${MIN}.${PAT}"; PRERELEASE=""; DISPLAY_NAME="OmniMail"
elif [[ "$VERSION" =~ $BETA_RE ]]; then
  CHANNEL="beta"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="${BASH_REMATCH[4]}"
  PKG_VER="v${MAJ}.${MIN}.${PAT}.beta.${REV}"; BASE_VER="${MAJ}.${MIN}.${PAT}"; PRERELEASE="beta.${REV}"; DISPLAY_NAME="OmniMail (Beta)"
elif [[ "$VERSION" =~ $ALPHA_RE ]]; then
  CHANNEL="alpha"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="${BASH_REMATCH[4]}"
  PKG_VER="v${MAJ}.${MIN}.${PAT}.alpha.${REV}"; BASE_VER="${MAJ}.${MIN}.${PAT}"; PRERELEASE="alpha.${REV}"; DISPLAY_NAME="OmniMail (Alpha)"
else
  echo "非法版本号格式 '$VERSION'。支持：vX.Y.Z、vX.Y.Z-beta.N 或 vX.Y.Z-alpha.N。" >&2
  exit 1
fi

for seg in "$MAJ" "$MIN" "$PAT" "$REV"; do
  if (( seg < 0 || seg > 65535 )); then
    echo "版本号段值 '$seg' 超出范围 (0..65535)。" >&2; exit 1
  fi
done

case "$TARGET_ARCH" in
  all) ARCH_LIST=("amd64" "arm64") ;;
  amd64|arm64) ARCH_LIST=("$TARGET_ARCH") ;;
  *) echo "不支持的目标架构 '$TARGET_ARCH'（支持：all、amd64、arm64）。" >&2; exit 1 ;;
esac

to_host_path() {
  if command -v cygpath >/dev/null 2>&1; then cygpath -m "$1"; else printf '%s' "$1"; fi
}

BUILD_TIME="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DESKTOP_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"
REPO_ROOT="$(cd "$DESKTOP_DIR/.." && pwd)"
RELEASE_DIR="$REPO_ROOT/dist/release/$VERSION"
WORK_DIR="$(mktemp -d "${TMPDIR:-/tmp}/omnimail-linuxpkg.XXXXXX")"
trap 'rm -rf "$WORK_DIR"' EXIT

echo "==> 发布构建元数据：Version=$VERSION | PackageVer=$PKG_VER | Channel=$CHANNEL | Arch=${ARCH_LIST[*]}"

pushd "$DESKTOP_DIR" >/dev/null
echo "==> [1/4] 生成 Wails TypeScript 绑定与前端生产构建..."
BIND_TAGS="bindings,purego,gtk3"
if [[ "${OS:-}" == "Windows_NT" ]]; then BIND_TAGS="bindings"; elif [[ "$(uname -s)" == "Darwin" ]]; then BIND_TAGS="bindings,purego"; fi
CGO_ENABLED=0 wails3 generate bindings -ts -i -f "-tags=${BIND_TAGS}" .
pnpm --dir frontend build

if [[ -f "$REPO_ROOT/.env.oauth.local" ]]; then
  while IFS= read -r raw_line || [[ -n "$raw_line" ]]; do
    line="${raw_line%$'\r'}"
    line="${line#"${line%%[![:space:]]*}"}"; line="${line%"${line##*[![:space:]]}"}"
    [[ -z "$line" || "$line" == \#* || "$line" != *=* ]] && continue
    k="${line%%=*}"; v="${line#*=}"
    k="${k%"${k##*[![:space:]]}"}"; v="${v#"${v%%[![:space:]]*}"}"; v="${v%"${v##*[![:space:]]}"}"
    v="${v%\"}"; v="${v#\"}"; v="${v%\'}"; v="${v#\'}"
    if [[ -n "$k" && -z "${!k:-}" ]]; then export "$k=$v"; fi
  done < "$REPO_ROOT/.env.oauth.local"
fi

LDFLAGS="-s -w -X main.AppVersion=${VERSION} -X main.ReleaseChannel=${CHANNEL} -X main.BuildTime=${BUILD_TIME} -X main.ReleaseRepo=${RELEASE_REPO}"
G_CID="${GOOGLE_OAUTH_CLIENT_ID:-${OMNIMAIL_GOOGLE_CLIENT_ID:-}}"
G_SEC="${GOOGLE_OAUTH_CLIENT_SECRET:-${OMNIMAIL_GOOGLE_CLIENT_SECRET:-}}"
O_CID="${OUTLOOK_OAUTH_CLIENT_ID:-${OMNIMAIL_OUTLOOK_CLIENT_ID:-}}"
[[ -n "$G_CID" ]] && LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.googleClientID=${G_CID}"
[[ -n "$G_SEC" ]] && LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.googleClientSecret=${G_SEC}"
[[ -n "$O_CID" ]] && LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.outlookClientID=${O_CID}"

echo "==> [2/4] 编译纯 Go Linux 二进制 (CGO_ENABLED=0, purego,gtk3)..."
for arch in "${ARCH_LIST[@]}"; do
  BIN_HOST="$(to_host_path "$WORK_DIR/omnimail-$arch")"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -tags "production,purego,gtk3" -trimpath -buildvcs=false -ldflags="$LDFLAGS" -o "$BIN_HOST" .
done
popd >/dev/null

mkdir -p "$RELEASE_DIR"
SUMS_FILE="$RELEASE_DIR/SHA256SUMS.txt"
DESKTOP_ENTRY="$WORK_DIR/com.omnimail.desktop.client.desktop"
sed "s/{{DISPLAY_NAME}}/${DISPLAY_NAME}/g" "$SCRIPT_DIR/com.omnimail.desktop.client.desktop.tmpl" > "$DESKTOP_ENTRY"

HOOK_SCRIPT="$WORK_DIR/deb-desktop-hook.sh"
cat > "$HOOK_SCRIPT" <<'EOF'
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database -q /usr/share/applications || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -q -t -f /usr/share/icons/hicolor || true
fi
exit 0
EOF

ICON_HOST="$(to_host_path "$DESKTOP_DIR/build/appicon.png")"
LICENSE_HOST="$(to_host_path "$REPO_ROOT/LICENSE")"
DESKTOP_HOST="$(to_host_path "$DESKTOP_ENTRY")"
HOOK_HOST="$(to_host_path "$HOOK_SCRIPT")"
OUT_DIR_HOST="$(to_host_path "$RELEASE_DIR")"

echo "==> [3/4] 使用 Wails 内置 nFPM 组装标准 Debian/Ubuntu .deb 软件包..."
for arch in "${ARCH_LIST[@]}"; do
  BIN_HOST="$(to_host_path "$WORK_DIR/omnimail-$arch")"
  NFPM_CFG="$WORK_DIR/nfpm-${arch}.yaml"
  cat > "$NFPM_CFG" <<EOF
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
license: "MIT"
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
  - src: "${BIN_HOST}"
    dst: "/usr/bin/omnimail"
    file_info:
      mode: 0755
  - src: "${DESKTOP_HOST}"
    dst: "/usr/share/applications/com.omnimail.desktop.client.desktop"
    file_info:
      mode: 0644
  - src: "${ICON_HOST}"
    dst: "/usr/share/icons/hicolor/512x512/apps/com.omnimail.desktop.client.png"
    file_info:
      mode: 0644
  - src: "${LICENSE_HOST}"
    dst: "/usr/share/doc/omnimail/copyright"
    file_info:
      mode: 0644
EOF

  PKG_BASE="OmniMail-linux-${arch}-${PKG_VER}"
  DEB_NAME="${PKG_BASE}.deb"
  DEB_OUT="$RELEASE_DIR/$DEB_NAME"
  rm -f "$DEB_OUT"
  wails3 tool package -format deb -name "$PKG_BASE" -config "$(to_host_path "$NFPM_CFG")" -out "$OUT_DIR_HOST"
  test -s "$DEB_OUT"

  if command -v sha256sum >/dev/null 2>&1; then
    DEB_SHA="$(sha256sum "$DEB_OUT" | awk '{print tolower($1)}')"
  else
    DEB_SHA="$(shasum -a 256 "$DEB_OUT" | awk '{print tolower($1)}')"
  fi
  if [[ -f "$SUMS_FILE" ]]; then
    grep -v " ${DEB_NAME}\$" "$SUMS_FILE" > "${SUMS_FILE}.tmp" || true
    mv "${SUMS_FILE}.tmp" "$SUMS_FILE"
  fi
  printf '%s  %s\n' "$DEB_SHA" "$DEB_NAME" >> "$SUMS_FILE"
  echo "==> [4/4] Linux DEB 构建成功 [$VERSION | $CHANNEL | arch: $arch] -> $DEB_OUT"
done
