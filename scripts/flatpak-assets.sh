#!/bin/sh
set -eu

APP_ID="io.github.KamishiroIyamoto.mtproxy-checker-gui"
PREFIX="${1:?usage: $0 <prefix>}"

VERSION="${VERSION:-}"
DATE="${DATE:-}"
RELEASE_URL="${RELEASE_URL:-}"

[ -n "$VERSION" ] || { echo "VERSION is required" >&2; exit 1; }
[ -n "$DATE" ] || DATE="$(date -u +%F)"
[ -n "$RELEASE_URL" ] || RELEASE_URL="https://github.com/${GITHUB_REPOSITORY:-KamishiroIyamoto/mtproxy-checker-gui}/releases"

export VERSION DATE RELEASE_URL

mkdir -p "$PREFIX/share/metainfo" "$PREFIX/share/icons/hicolor/256x256/apps"

envsubst '${VERSION} ${DATE} ${RELEASE_URL}' \
  < assets/metainfo.xml.tmpl \
  > "$PREFIX/share/metainfo/$APP_ID.metainfo.xml"

install -m 644 assets/icon-256.png \
  "$PREFIX/share/icons/hicolor/256x256/apps/$APP_ID.png"