#!/usr/bin/env bash
set -euo pipefail

VERSION="v0.0.1"
RELEASE_REPO="mibgb65-cloud/OmniMail-APP"
TARGET_ARCH="all"
TARGET_FORMAT="all"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version|-v) VERSION="${2:-}"; shift 2 ;;
    --repo|-r) RELEASE_REPO="${2:-}"; shift 2 ;;
    --arch|-a) TARGET_ARCH="${2:-}"; shift 2 ;;
    --format|-f) TARGET_FORMAT="${2:-}"; shift 2 ;;
    *) echo "未知参数: $1" >&2; exit 1 ;;
  esac
done

VERSION="$(printf '%s' "$VERSION" | xargs)"
STABLE_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
BETA_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)[.-]beta\.([1-9][0-9]*)$'
ALPHA_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)[.-]alpha\.([1-9][0-9]*)$'

if [[ "$VERSION" =~ $STABLE_RE ]]; then
  CHANNEL="stable"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="0"
  PKG_VER="v${MAJ}.${MIN}.${PAT}"; BASE_VER="${MAJ}.${MIN}.${PAT}"; PRERELEASE=""; ARCH_PKGVER="${BASE_VER}"
  DISPLAY_NAME="OmniMail"
elif [[ "$VERSION" =~ $BETA_RE ]]; then
  CHANNEL="beta"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="${BASH_REMATCH[4]}"
  PKG_VER="v${MAJ}.${MIN}.${PAT}.beta.${REV}"; BASE_VER="${MAJ}.${MIN}.${PAT}"; PRERELEASE="beta.${REV}"
  ARCH_PKGVER="${BASE_VER}beta${REV}"; DISPLAY_NAME="OmniMail (Beta)"
elif [[ "$VERSION" =~ $ALPHA_RE ]]; then
  CHANNEL="alpha"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="${BASH_REMATCH[4]}"
  PKG_VER="v${MAJ}.${MIN}.${PAT}.alpha.${REV}"; BASE_VER="${MAJ}.${MIN}.${PAT}"; PRERELEASE="alpha.${REV}"
  ARCH_PKGVER="${BASE_VER}alpha${REV}"; DISPLAY_NAME="OmniMail (Alpha)"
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

WANT_DEB=0; WANT_ARCH=0; WANT_APPIMAGE=0
IFS=',' read -r -a RAW_FORMATS <<< "$TARGET_FORMAT"
for fmt in "${RAW_FORMATS[@]}"; do
  fmt_clean="$(printf '%s' "$fmt" | tr '[:upper:]' '[:lower:]' | xargs)"
  case "$fmt_clean" in
    all) WANT_DEB=1; WANT_ARCH=1; WANT_APPIMAGE=1 ;;
    deb) WANT_DEB=1 ;;
    arch|archlinux) WANT_ARCH=1 ;;
    appimage) WANT_APPIMAGE=1 ;;
    *) echo "不支持的打包格式 '$fmt_clean'（支持：all、deb、archlinux、appimage，可逗号分隔）。" >&2; exit 1 ;;
  esac
done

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

# shellcheck source=desktop/build/linux/build-linux-packages.sh
source "$SCRIPT_DIR/build-linux-packages.sh"

echo "==> 发布构建元数据：Version=$VERSION | PackageVer=$PKG_VER | Channel=$CHANNEL | Arch=${ARCH_LIST[*]} | Format=$TARGET_FORMAT"

pushd "$DESKTOP_DIR" >/dev/null
echo "==> [1/3] 生成 Wails TypeScript 绑定与前端生产构建..."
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
if [[ -n "$G_CID" ]]; then LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.googleClientID=${G_CID}"; fi
if [[ -n "$G_SEC" ]]; then LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.googleClientSecret=${G_SEC}"; fi
if [[ -n "$O_CID" ]]; then LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.outlookClientID=${O_CID}"; fi

echo "==> [2/3] 编译纯 Go Linux 二进制 (CGO_ENABLED=0, purego,gtk3)..."
for arch in "${ARCH_LIST[@]}"; do
  BIN_HOST="$(to_host_path "$WORK_DIR/omnimail-$arch")"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -tags "production,purego,gtk3" -trimpath -buildvcs=false -ldflags="$LDFLAGS" -o "$BIN_HOST" .
done
popd >/dev/null

mkdir -p "$RELEASE_DIR"
SUMS_FILE="$RELEASE_DIR/SHA256SUMS.txt"
SYS_DESKTOP_ENTRY="$WORK_DIR/com.omnimail.desktop.client.sys.desktop"
APPIMAGE_DESKTOP_ENTRY="$WORK_DIR/com.omnimail.desktop.client.appimage.desktop"
sed -e "s/{{DISPLAY_NAME}}/${DISPLAY_NAME}/g" -e "s|{{EXEC_CMD}}|/usr/bin/omnimail %U|g" \
  "$SCRIPT_DIR/com.omnimail.desktop.client.desktop.tmpl" | tr -d '\r' > "$SYS_DESKTOP_ENTRY"
sed -e "s/{{DISPLAY_NAME}}/${DISPLAY_NAME}/g" -e "s|{{EXEC_CMD}}|omnimail %U|g" \
  "$SCRIPT_DIR/com.omnimail.desktop.client.desktop.tmpl" | tr -d '\r' > "$APPIMAGE_DESKTOP_ENTRY"

HOOK_SCRIPT="$WORK_DIR/linux-desktop-hook.sh"
tr -d '\r' > "$HOOK_SCRIPT" <<'EOF'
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
SYS_DESKTOP_HOST="$(to_host_path "$SYS_DESKTOP_ENTRY")"
HOOK_HOST="$(to_host_path "$HOOK_SCRIPT")"
OUT_DIR_HOST="$(to_host_path "$RELEASE_DIR")"

echo "==> [3/3] 打包目标 Linux 发行格式..."
for arch in "${ARCH_LIST[@]}"; do
  BIN_PATH="$WORK_DIR/omnimail-$arch"
  BIN_HOST="$(to_host_path "$BIN_PATH")"
  if (( WANT_DEB == 1 )); then build_deb_package "$arch" "$BIN_HOST"; fi
  if (( WANT_ARCH == 1 )); then build_archlinux_package "$arch" "$BIN_HOST"; fi
  if (( WANT_APPIMAGE == 1 )); then build_appimage_package "$arch" "$BIN_PATH"; fi
done
