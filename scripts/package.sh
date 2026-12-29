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
    go build -trimpath -buildvcs=false -ldflags "$FLAGS" -o manager ./cmd/manager
    go build -trimpath -buildvcs=false -ldflags "$FLAGS" -o installer ./cmd/installer
    go build -trimpath -buildvcs=false -ldflags "$FLAGS" -o compute-admin ./cmd/compute-admin
    go build -trimpath -buildvcs=false -ldflags "$FLAGS" -o telemetry ./cmd/telemetry
    ./installer --self-test
    ./installer --version | grep -F "installer $VERSION"
    ./manager --version | grep -F "manager $VERSION"
)
ROOT="$WORK/root"
MANAGER_ROOT="$WORK/manager-root"
install -d "$MANAGER_ROOT/DEBIAN" "$MANAGER_ROOT/usr/bin" "$MANAGER_ROOT/usr/share/applications" "$MANAGER_ROOT/usr/share/icons/hicolor/scalable/apps" "$MANAGER_ROOT/usr/share/doc/intel-graphics-assistant"
cc -O2 -Wall -Wextra -Wno-deprecated-declarations packaging/native-window.c -o "$WORK/graphics-window" $(pkg-config --cflags --libs gtk+-3.0 webkit2gtk-4.1)
strip --strip-unneeded "$WORK/graphics-window"
cc -std=c11 -O2 -Wall -Wextra -Werror packaging/compute-probe.c -o "$WORK/compute-probe" -ldl
strip --strip-unneeded "$WORK/compute-probe"
cc -std=c11 -O2 -Wall -Wextra -Werror packaging/render-probe.c -o "$WORK/render-probe" -ldl
strip --strip-unneeded "$WORK/render-probe"
install -d "$ROOT/DEBIAN" "$ROOT/usr/bin" "$ROOT/usr/share/applications" "$ROOT/usr/share/icons/hicolor/scalable/apps" "$ROOT/usr/share/doc/intel-graphics-installer"
install -m 0755 packaging/deb/postinst packaging/deb/prerm "$ROOT/DEBIAN/"
install -m 0755 "$WORK/installer" "$ROOT/usr/bin/intel-graphics-installer"
install -m 0755 "$WORK/manager" "$MANAGER_ROOT/usr/bin/intel-graphics-manager"
install -m 0644 packaging/deb/software.desktop "$MANAGER_ROOT/usr/share/applications/intel-graphics-manager-community.desktop"
install -D -m 0755 "$WORK/compute-admin" "$ROOT/usr/lib/intel-graphics-assistant/compute-admin"
install -D -m 0755 "$WORK/telemetry" "$ROOT/usr/lib/intel-graphics-assistant/telemetry"
install -D -m 0644 packaging/systemd/intel-graphics-telemetry.service "$ROOT/usr/lib/systemd/system/intel-graphics-telemetry.service"
for unit in intel-graphics-integration.service intel-graphics-integration.timer; do
    install -D -m 0644 "packaging/systemd/$unit" "$ROOT/usr/lib/systemd/system/$unit"
done
install -D -m 0755 packaging/global/global-media "$ROOT/usr/lib/intel-graphics-assistant/global-media"
install -D -m 0644 packaging/systemd/intel-graphics-media-recovery.service "$ROOT/usr/lib/systemd/system/intel-graphics-media-recovery.service"
install -D -m 0755 packaging/global/global-graphics "$ROOT/usr/lib/intel-graphics-assistant/global-graphics"
install -D -m 0644 packaging/systemd/intel-graphics-global-recovery.service "$ROOT/usr/lib/systemd/system/intel-graphics-global-recovery.service"
install -D -m 0755 "$WORK/compute-probe" "$ROOT/usr/lib/intel-graphics-assistant/compute-probe"
install -D -m 0755 "$WORK/render-probe" "$ROOT/usr/lib/intel-graphics-assistant/render-probe"
install -D -m 0755 "$WORK/graphics-window" "$ROOT/usr/lib/intel-graphics-assistant/graphics-window"
install -m 0644 packaging/deb/assistant.desktop "$ROOT/usr/share/applications/intel-graphics-assistant-community.desktop"
install -m 0644 packaging/deb/icon.svg "$ROOT/usr/share/icons/hicolor/scalable/apps/intel-graphics-assistant-community.svg"
install -m 0644 packaging/deb/software.svg "$MANAGER_ROOT/usr/share/icons/hicolor/scalable/apps/intel-graphics-software-community.svg"
install -m 0644 packaging/deb/README-user.txt "$ROOT/usr/share/doc/intel-graphics-installer/README"
install -m 0644 LICENSE NOTICE "$ROOT/usr/share/doc/intel-graphics-installer/"
install -m 0644 "$(go env GOROOT)/LICENSE" "$ROOT/usr/share/doc/intel-graphics-installer/GO-LICENSE"
if [ -f "$(go env GOROOT)/PATENTS" ]; then install -m 0644 "$(go env GOROOT)/PATENTS" "$ROOT/usr/share/doc/intel-graphics-installer/GO-PATENTS"; fi
DOC="$ROOT/usr/share/doc/intel-graphics-installer"
install -D -m 0644 packaging/deb/org.linuxgraphicsassistant.policy "$ROOT/usr/share/polkit-1/actions/org.linuxgraphicsassistant.policy"
install -m 0644 packaging/deb/copyright "$DOC/copyright"
install -m 0644 ACKNOWLEDGEMENTS.md "$DOC/ACKNOWLEDGEMENTS.md"
install -m 0644 docs/legal/*.md "$DOC/"
GOROOT=$(go env GOROOT)
# Preserve available toolchain notices with original paths. This inventory is
# deliberately broader than the linked packages; it is not a legal attestation.
for folder in "$GOROOT/src/vendor" "$GOROOT/src/crypto" "$GOROOT/src/internal"; do
    [ -d "$folder" ] || continue
    find "$folder" -type f \( -iname 'license*' -o -iname 'copyright*' -o -iname 'notice*' -o -iname 'patents*' -o -iname 'copying*' \) -print | while IFS= read -r notice; do
        rel=${notice#"$GOROOT/"}
        install -D -m 0644 "$notice" "$DOC/go-notices/$rel"
    done
done
sed -e "s/@VERSION@/$DEB_VERSION/g" packaging/deb/control.in > "$ROOT/DEBIAN/control"
DEB="intel-graphics-installer_${DEB_VERSION}_amd64.deb"
MANAGER_DEB="intel-graphics-assistant_${DEB_VERSION}_amd64.deb"
sed -e "s/@VERSION@/$DEB_VERSION/g" packaging/deb/manager-control.in > "$MANAGER_ROOT/DEBIAN/control"
cp -a "$DOC/." "$MANAGER_ROOT/usr/share/doc/intel-graphics-assistant/"
sed -i 's|/usr/share/doc/intel-graphics-assistant/|/usr/share/doc/intel-graphics-installer/|g' "$DOC/copyright"
dpkg-deb --root-owner-group --build "$MANAGER_ROOT" "$WORK/$MANAGER_DEB"
dpkg-deb -x "$WORK/$MANAGER_DEB" "$WORK/verify-manager"
test "$(dpkg-deb -f "$WORK/$MANAGER_DEB" Version)" = "$DEB_VERSION"
test "$(dpkg-deb -f "$WORK/$MANAGER_DEB" Package)" = intel-graphics-assistant
install -D -m 0644 "$WORK/$MANAGER_DEB" "$ROOT/usr/lib/intel-graphics-assistant/payload/manager.deb"
sha256sum "$WORK/$MANAGER_DEB" | cut -d ' ' -f 1 > "$ROOT/usr/lib/intel-graphics-assistant/payload/manager.sha256"
dpkg-deb --root-owner-group --build "$ROOT" "$WORK/$DEB"
dpkg-deb --info "$WORK/$DEB" > /dev/null
[ "$(dpkg-deb -f "$WORK/$DEB" Version)" = "$DEB_VERSION" ]
dpkg-deb -x "$WORK/$DEB" "$WORK/verify"
"$WORK/verify/usr/bin/intel-graphics-installer" --version | grep -F "installer $VERSION"
test ! -e "$WORK/verify/usr/bin/intel-graphics-manager"
test ! -e "$WORK/verify/usr/share/applications/intel-graphics-manager-community.desktop"
test ! -e "$WORK/verify-manager/usr/bin/intel-graphics-installer"
"$WORK/verify-manager/usr/bin/intel-graphics-manager" --version | grep -F "manager $VERSION"
test -x "$WORK/verify/usr/lib/intel-graphics-assistant/compute-admin"
test -x "$WORK/verify/usr/lib/intel-graphics-assistant/compute-probe"
test -x "$WORK/verify/usr/lib/intel-graphics-assistant/render-probe"
test -x "$WORK/verify/usr/lib/intel-graphics-assistant/telemetry"
test -f "$WORK/verify/usr/lib/systemd/system/intel-graphics-telemetry.service"
test -f "$WORK/verify/usr/lib/systemd/system/intel-graphics-integration.service"
test -f "$WORK/verify/usr/lib/systemd/system/intel-graphics-integration.timer"
grep -Fx 'Exec=/usr/bin/intel-graphics-manager' "$WORK/verify-manager/usr/share/applications/intel-graphics-manager-community.desktop"
exec 9>"$OUT/.publish.lock"
flock -x 9
cmp "$WORK/$MANAGER_DEB" "$WORK/verify/usr/lib/intel-graphics-assistant/payload/manager.deb"
test "$(sha256sum "$WORK/$MANAGER_DEB" | cut -d ' ' -f 1)" = "$(cat "$WORK/verify/usr/lib/intel-graphics-assistant/payload/manager.sha256")"
for artifact in "$DEB"; do
    pending=$(mktemp "$OUT/.publish-XXXXXXXX")
    if ! install -m 0644 "$WORK/$artifact" "$pending" || ! mv -f -- "$pending" "$OUT/$artifact"; then
        rm -f -- "$pending"; exit 1
    fi
done
./scripts/retain-dist.sh "$OUT" "$DEB"
go version > "$OUT/BUILD-TOOLCHAIN.txt"
