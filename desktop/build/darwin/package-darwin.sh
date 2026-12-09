#!/usr/bin/env bash
set -euo pipefail

VERSION="v0.0.1"
RELEASE_REPO="mibgb65-cloud/OmniMail-APP"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version|-v) VERSION="${2:-}"; shift 2 ;;
    --repo|-r) RELEASE_REPO="${2:-}"; shift 2 ;;
    *) echo "未知参数: $1" >&2; exit 1 ;;
  esac
done

VERSION="$(printf '%s' "$VERSION" | xargs)"
STABLE_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
BETA_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)[.-]beta\.([1-9][0-9]*)$'
ALPHA_RE='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)[.-]alpha\.([1-9][0-9]*)$'

if [[ "$VERSION" =~ $STABLE_RE ]]; then
  CHANNEL="stable"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="0"
  PKG_VER="v${MAJ}.${MIN}.${PAT}"; DISPLAY_NAME="OmniMail"
elif [[ "$VERSION" =~ $BETA_RE ]]; then
  CHANNEL="beta"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="${BASH_REMATCH[4]}"
  PKG_VER="v${MAJ}.${MIN}.${PAT}.beta.${REV}"; DISPLAY_NAME="OmniMail (Beta)"
elif [[ "$VERSION" =~ $ALPHA_RE ]]; then
  CHANNEL="alpha"; MAJ="${BASH_REMATCH[1]}"; MIN="${BASH_REMATCH[2]}"; PAT="${BASH_REMATCH[3]}"; REV="${BASH_REMATCH[4]}"
  PKG_VER="v${MAJ}.${MIN}.${PAT}.alpha.${REV}"; DISPLAY_NAME="OmniMail (Alpha)"
else
  echo "非法版本号格式 '$VERSION'。支持：vX.Y.Z、vX.Y.Z-beta.N 或 vX.Y.Z-alpha.N。" >&2
  exit 1
fi

for seg in "$MAJ" "$MIN" "$PAT" "$REV"; do
  if (( seg < 0 || seg > 65535 )); then
    echo "版本号段值 '$seg' 超出范围 (0..65535)。" >&2; exit 1
  fi
done

SHORT_VERSION="${MAJ}.${MIN}.${PAT}"
BUNDLE_VERSION="${MAJ}.${MIN}.${PAT}.${REV}"
BUILD_TIME="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DESKTOP_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"
REPO_ROOT="$(cd "$DESKTOP_DIR/.." && pwd)"
RELEASE_DIR="$REPO_ROOT/dist/release/$VERSION"
DMG_NAME="OmniMail-macos-universal-${PKG_VER}.dmg"
DMG_OUT="$RELEASE_DIR/$DMG_NAME"
WORK_DIR="$(mktemp -d "${TMPDIR:-/tmp}/omnimail-macpkg.XXXXXX")"
KEYCHAIN_PATH=""

cleanup() {
  if [[ -n "$KEYCHAIN_PATH" && -f "$KEYCHAIN_PATH" ]]; then
    security delete-keychain "$KEYCHAIN_PATH" >/dev/null 2>&1 || true
  fi
  rm -rf "$WORK_DIR"
}
trap cleanup EXIT

echo "==> 发布构建元数据：Version=$VERSION | PackageVer=$PKG_VER | Channel=$CHANNEL | BundleVersion=$BUNDLE_VERSION"

pushd "$DESKTOP_DIR" >/dev/null
echo "==> [1/5] 生成 Wails TypeScript 绑定与前端生产构建..."
wails3 generate bindings -ts -i -f "-tags=bindings" .
pnpm --dir frontend build

echo "==> [2/5] 生成多尺寸应用图标资源 (icon.icns)..."
# macOS 图标单独放在 desktop/build/darwin/appicon.png：1024×1024 画布、内容 824×824，
# 四周留白符合 Apple 图标网格，Dock 里的大小才和其它应用一致；Windows 仍用 desktop/build/appicon.png。
ICON_SRC="$DESKTOP_DIR/build/darwin/appicon.png"
ICONSET_DIR="$WORK_DIR/icon.iconset"
mkdir -p "$ICONSET_DIR"
for sz in 16 32 128 256 512; do
  sips -z "$sz" "$sz" "$ICON_SRC" --out "$ICONSET_DIR/icon_${sz}x${sz}.png" >/dev/null
  sz2=$((sz * 2))
  sips -z "$sz2" "$sz2" "$ICON_SRC" --out "$ICONSET_DIR/icon_${sz}x${sz}@2x.png" >/dev/null
done
ICNS_OUT="$WORK_DIR/icon.icns"
iconutil -c icns "$ICONSET_DIR" -o "$ICNS_OUT"

echo "==> [3/5] 编译 macOS 双架构二进制并合成 Universal Binary..."
if [[ -f "$REPO_ROOT/.env.oauth.local" ]]; then
  while IFS= read -r raw_line || [[ -n "$raw_line" ]]; do
    line="${raw_line%$'\r'}"
    line="${line#"${line%%[![:space:]]*}"}"
    line="${line%"${line##*[![:space:]]}"}"
    [[ -z "$line" || "$line" == \#* || "$line" != *=* ]] && continue
    k="${line%%=*}"
    v="${line#*=}"
    k="${k%"${k##*[![:space:]]}"}"
    v="${v#"${v%%[![:space:]]*}"}"
    v="${v%"${v##*[![:space:]]}"}"
    v="${v%\"}"; v="${v#\"}"
    v="${v%\'}"; v="${v#\'}"
    if [[ -n "$k" && -z "${!k:-}" ]]; then
      export "$k=$v"
    fi
  done < "$REPO_ROOT/.env.oauth.local"
fi
LDFLAGS="-s -w -X main.AppVersion=${VERSION} -X main.ReleaseChannel=${CHANNEL} -X main.BuildTime=${BUILD_TIME} -X main.ReleaseRepo=${RELEASE_REPO}"
G_CID="${GOOGLE_OAUTH_CLIENT_ID:-${OMNIMAIL_GOOGLE_CLIENT_ID:-}}"
G_SEC="${GOOGLE_OAUTH_CLIENT_SECRET:-${OMNIMAIL_GOOGLE_CLIENT_SECRET:-}}"
O_CID="${OUTLOOK_OAUTH_CLIENT_ID:-${OMNIMAIL_OUTLOOK_CLIENT_ID:-}}"
[[ -n "$G_CID" ]] && LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.googleClientID=${G_CID}"
[[ -n "$G_SEC" ]] && LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.googleClientSecret=${G_SEC}"
[[ -n "$O_CID" ]] && LDFLAGS="$LDFLAGS -X omnimail/internal/oauth.outlookClientID=${O_CID}"
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -tags "production,purego" -trimpath -buildvcs=false -ldflags="$LDFLAGS" -o "$WORK_DIR/bin_arm64" .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -tags "production,purego" -trimpath -buildvcs=false -ldflags="$LDFLAGS" -o "$WORK_DIR/bin_amd64" .
popd >/dev/null

APP_BUNDLE="$WORK_DIR/dmg-stage/OmniMail.app"
mkdir -p "$APP_BUNDLE/Contents/MacOS" "$APP_BUNDLE/Contents/Resources"
lipo -create -output "$APP_BUNDLE/Contents/MacOS/OmniMail" "$WORK_DIR/bin_arm64" "$WORK_DIR/bin_amd64"
chmod 0755 "$APP_BUNDLE/Contents/MacOS/OmniMail"
ARCHS="$(lipo -archs "$APP_BUNDLE/Contents/MacOS/OmniMail")"
if [[ "$ARCHS" != *"arm64"* || "$ARCHS" != *"x86_64"* ]]; then
  echo "Universal 二进制架构校验失败，实际架构: $ARCHS" >&2; exit 1
fi

echo "==> [4/5] 组装 OmniMail.app Bundle 并执行代码签名..."
cp "$ICNS_OUT" "$APP_BUNDLE/Contents/Resources/icon.icns"
sed -e "s/{{DISPLAY_NAME}}/${DISPLAY_NAME}/g" \
    -e "s/{{SHORT_VERSION}}/${SHORT_VERSION}/g" \
    -e "s/{{BUNDLE_VERSION}}/${BUNDLE_VERSION}/g" \
    "$SCRIPT_DIR/Info.plist.tmpl" > "$APP_BUNDLE/Contents/Info.plist"

if [[ -n "${APPLE_CERT_P12_BASE64:-}" ]]; then
  P12_FILE="$WORK_DIR/cert.p12"
  printf '%s' "$APPLE_CERT_P12_BASE64" | base64 --decode > "$P12_FILE"
  KC_PASS="$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 24 || echo 'omnimail-temp-kc')"
  KEYCHAIN_PATH="$WORK_DIR/signing.keychain-db"
  security create-keychain -p "$KC_PASS" "$KEYCHAIN_PATH"
  security set-keychain-settings -lut 21600 "$KEYCHAIN_PATH"
  security unlock-keychain -p "$KC_PASS" "$KEYCHAIN_PATH"
  security import "$P12_FILE" -P "${APPLE_CERT_PASSWORD:-}" -A -t cert -f pkcs12 -k "$KEYCHAIN_PATH"
  security list-keychains -d user -s "$KEYCHAIN_PATH" $(security list-keychains -d user | tr -d '"')
  security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$KC_PASS" "$KEYCHAIN_PATH" >/dev/null
  SIGN_ID="${APPLE_SIGN_IDENTITY:-Developer ID Application}"
  codesign --force --deep --options runtime --timestamp --keychain "$KEYCHAIN_PATH" --sign "$SIGN_ID" "$APP_BUNDLE"
else
  codesign --force --deep --sign - "$APP_BUNDLE"
fi
codesign --verify --verbose=2 "$APP_BUNDLE"

echo "==> [5/5] 封装 UDZO Universal DMG 并更新 SHA256SUMS.txt..."
ln -s /Applications "$WORK_DIR/dmg-stage/Applications"
mkdir -p "$RELEASE_DIR"
rm -f "$DMG_OUT"
hdiutil create -volname "OmniMail" -srcfolder "$WORK_DIR/dmg-stage" -ov -format UDZO "$DMG_OUT" >/dev/null

if [[ -n "${APPLE_NOTARY_KEY_ID:-}" && -n "${APPLE_NOTARY_ISSUER_ID:-}" && -n "${APPLE_NOTARY_PRIVATE_KEY_BASE64:-}" ]]; then
  API_KEY_FILE="$WORK_DIR/AuthKey_${APPLE_NOTARY_KEY_ID}.p8"
  printf '%s' "$APPLE_NOTARY_PRIVATE_KEY_BASE64" | base64 --decode > "$API_KEY_FILE"
  xcrun notarytool submit "$DMG_OUT" --key "$API_KEY_FILE" --key-id "$APPLE_NOTARY_KEY_ID" --issuer "$APPLE_NOTARY_ISSUER_ID" --wait
  xcrun stapler staple "$DMG_OUT"
fi

DMG_SHA="$(shasum -a 256 "$DMG_OUT" | awk '{print tolower($1)}')"
SUMS_FILE="$RELEASE_DIR/SHA256SUMS.txt"
if [[ -f "$SUMS_FILE" ]]; then
  grep -v " ${DMG_NAME}\$" "$SUMS_FILE" > "${SUMS_FILE}.tmp" || true
  mv "${SUMS_FILE}.tmp" "$SUMS_FILE"
fi
printf '%s  %s\n' "$DMG_SHA" "$DMG_NAME" >> "$SUMS_FILE"
echo "macOS Universal DMG 构建成功 [$VERSION | $CHANNEL | archs: $ARCHS] -> $DMG_OUT"
