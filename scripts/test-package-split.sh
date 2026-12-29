#!/bin/sh
# Exercise Debian ownership migration in an isolated dpkg root, never the host database.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d); trap 'rm -rf -- "$work"' EXIT
root="$work/system"; mkdir -p "$root/var/lib/dpkg"; touch "$root/var/lib/dpkg/status"
old=1.2.3; new=1.3.0; next=1.3.1
build(){
  name=$1; v=$2; kind=$3; tree="$work/tree"
  rm -rf -- "$tree"; mkdir -p "$tree/DEBIAN" "$tree/usr/bin" "$tree/usr/share/applications" "$tree/usr/lib/intel-graphics-assistant"
  printf 'Package: %s\nVersion: %s\nArchitecture: amd64\nMaintainer: Test <test@example.invalid>\nDescription: split fixture\n' "$name" "$v" > "$tree/DEBIAN/control"
  if [ "$kind" = installer ]; then printf 'Replaces: intel-graphics-assistant (<< %s)\n' "$v" >> "$tree/DEBIAN/control"; fi
  if [ "$kind" = manager ]; then printf 'Depends: intel-graphics-installer (>= %s)\n' "$v" >> "$tree/DEBIAN/control"; fi
  if [ "$kind" != manager ]; then printf '%s\n' "$v" > "$tree/usr/bin/intel-graphics-installer"; printf 'helper %s\n' "$v" > "$tree/usr/lib/intel-graphics-assistant/compute-admin"; fi
  if [ "$kind" != installer ]; then printf '%s\n' "$v" > "$tree/usr/bin/intel-graphics-manager"; printf 'launcher\n' > "$tree/usr/share/applications/intel-graphics-manager-community.desktop"; fi
  dpkg-deb --root-owner-group --build "$tree" "$work/${name}_${v}_amd64.deb" >/dev/null
}
apply(){ dpkg --root="$root" --force-not-root --install "$work/$1" >/dev/null; }
# Fresh installation does not install the Manager.
build intel-graphics-installer "$new" installer
build intel-graphics-assistant "$new" manager
apply "intel-graphics-installer_${new}_amd64.deb"
test ! -e "$root/usr/bin/intel-graphics-manager"
apply "intel-graphics-assistant_${new}_amd64.deb"
test "$(cat "$root/usr/bin/intel-graphics-manager")" = "$new"
build intel-graphics-installer "$next" installer
apply "intel-graphics-installer_${next}_amd64.deb"
test "$(cat "$root/usr/bin/intel-graphics-manager")" = "$new"
# Legacy combined package remains usable while the new installer takes ownership of shared files.
rm -rf -- "$root"; mkdir -p "$root/var/lib/dpkg"; touch "$root/var/lib/dpkg/status"
build intel-graphics-assistant "$old" combined
apply "intel-graphics-assistant_${old}_amd64.deb"
apply "intel-graphics-installer_${new}_amd64.deb"
test "$(cat "$root/usr/bin/intel-graphics-manager")" = "$old"
test "$(cat "$root/usr/bin/intel-graphics-installer")" = "$new"
apply "intel-graphics-assistant_${new}_amd64.deb"
test "$(cat "$root/usr/bin/intel-graphics-manager")" = "$new"
test "$(cat "$root/usr/lib/intel-graphics-assistant/compute-admin")" = "helper $new"
test "$(cat "$root/usr/bin/intel-graphics-installer")" = "$new"
# Both current archives and older historical archives remain available.
./scripts/retain-dist.sh "$work" "intel-graphics-installer_${new}_amd64.deb" "intel-graphics-assistant_${new}_amd64.deb"
(cd "$work"; sha256sum -c "SHA256SUMS-$new"; test "$(wc -l < "SHA256SUMS-$new")" -eq 2; test -f "intel-graphics-assistant_${old}_amd64.deb")
printf 'Package split and migration checks passed.\n'
