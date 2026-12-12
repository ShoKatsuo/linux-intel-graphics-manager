#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOTOOLCHAIN=local
VERSION=$(cat VERSION)
printf '%s\n' "$VERSION" | grep -Eq '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$'
DEB_VERSION=$(printf '%s' "$VERSION" | sed 's/-/~/')
OUT=${1:-dist}
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
WORK=$(mktemp -d)
trap 'rm -rf -- "$WORK"' EXIT
cp -R cmd internal go.mod "$WORK/"
FLAGS="-s -w -X graphicsmanager.local/community/internal/release.Version=$VERSION"
(
    cd "$WORK"
    go build -trimpath -buildvcs=false -ldflags "$FLAGS" -o cmd/installer/payload/manager ./cmd/manager
    go build -trimpath -buildvcs=false -ldflags "$FLAGS" -o installer ./cmd/installer
    ./installer --self-test
    ./installer --version | grep -F "installer $VERSION"
    ./cmd/installer/payload/manager --version | grep -F "manager $VERSION"
)
ROOT="$WORK/root"
install -d "$ROOT/DEBIAN" "$ROOT/usr/bin" "$ROOT/usr/share/applications" "$ROOT/usr/share/icons/hicolor/scalable/apps" "$ROOT/usr/share/doc/intel-graphics-assistant"
install -m 0755 "$WORK/installer" "$ROOT/usr/bin/intel-graphics-installer"
install -m 0644 packaging/deb/assistant.desktop "$ROOT/usr/share/applications/intel-graphics-assistant-community.desktop"
install -m 0644 packaging/deb/icon.svg "$ROOT/usr/share/icons/hicolor/scalable/apps/intel-graphics-assistant-community.svg"
install -m 0644 packaging/deb/README-user.txt "$ROOT/usr/share/doc/intel-graphics-assistant/README"
install -m 0644 "$(go env GOROOT)/LICENSE" "$ROOT/usr/share/doc/intel-graphics-assistant/GO-LICENSE"
if [ -f "$(go env GOROOT)/PATENTS" ]; then install -m 0644 "$(go env GOROOT)/PATENTS" "$ROOT/usr/share/doc/intel-graphics-assistant/GO-PATENTS"; fi
sed -e "s/@VERSION@/$DEB_VERSION/g" packaging/deb/control.in > "$ROOT/DEBIAN/control"
DEB="intel-graphics-assistant_${DEB_VERSION}_amd64.deb"
dpkg-deb --root-owner-group --build "$ROOT" "$WORK/$DEB"
dpkg-deb --info "$WORK/$DEB" > /dev/null
install -m 0644 "$WORK/$DEB" "$OUT/$DEB"
(cd "$OUT" && sha256sum "$DEB" > SHA256SUMS)
go version > "$OUT/BUILD-TOOLCHAIN.txt"
