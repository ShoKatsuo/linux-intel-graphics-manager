#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
helper=$(pwd)/scripts/retain-dist.sh
work=$(mktemp -d); trap 'rm -rf -- "$work"' EXIT
mkdir -p "$work/root/DEBIAN" "$work/dist"
for v in '0.5.0~alpha.9' '0.5.0~alpha.25' '0.5.0~alpha.26' '0.5.0~alpha.28' '0.6.0' '0.6.1'; do
    printf 'Package: intel-graphics-assistant\nVersion: %s\nArchitecture: amd64\nMaintainer: Test <test@example.invalid>\nDescription: retention fixture\n' "$v" > "$work/root/DEBIAN/control"
    dpkg-deb --build "$work/root" "$work/dist/intel-graphics-assistant_${v}_amd64.deb" >/dev/null
done
printf 'unknown\n' > "$work/dist/unknown.deb"
printf 'invalid\n' > "$work/dist/intel-graphics-assistant_0.5.0~alpha.8_amd64.deb"
ln -s unknown.deb "$work/dist/intel-graphics-assistant_0.5.0~alpha.7_amd64.deb"
"$helper" "$work/dist" 'intel-graphics-assistant_0.6.1_amd64.deb'
(cd "$work/dist"; test "$(wc -l < SHA256SUMS-0.6.1)" -eq 1; test -f intel-graphics-assistant_0.6.0_amd64.deb; grep -F 'intel-graphics-assistant_0.6.1_amd64.deb' SHA256SUMS-0.6.1)
(cd "$work/dist"; sha256sum -c SHA256SUMS-0.6.1; test -f unknown.deb; test -f 'intel-graphics-assistant_0.5.0~alpha.8_amd64.deb'; test -L 'intel-graphics-assistant_0.5.0~alpha.7_amd64.deb'; test -f 'intel-graphics-assistant_0.5.0~alpha.25_amd64.deb'; test -f 'intel-graphics-assistant_0.5.0~alpha.9_amd64.deb'; test -f 'intel-graphics-assistant_0.5.0~alpha.26_amd64.deb')

# Check preservation when publishing an older package too.
"$helper" "$work/dist" 'intel-graphics-assistant_0.5.0~alpha.9_amd64.deb'
(cd "$work/dist"; sha256sum -c SHA256SUMS-0.5.0-alpha.9; test "$(wc -l < SHA256SUMS-0.5.0-alpha.9)" -eq 1; grep -F "intel-graphics-assistant_0.5.0~alpha.9_amd64.deb" SHA256SUMS-0.5.0-alpha.9; test -f intel-graphics-assistant_0.6.0_amd64.deb)

(cd "$work/dist"; sha256sum -c SHA256SUMS-0.6.1; sha256sum -c SHA256SUMS-0.5.0-alpha.9)
