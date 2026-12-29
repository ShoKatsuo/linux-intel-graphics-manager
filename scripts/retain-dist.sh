#!/bin/sh
# Called under the output lock, only after the new packages are verified.
set -eu
cd "$1"
shift
valid(){
    [ -f "$1" ] && [ ! -L "$1" ] || return 1
    name=${1%%_*}
    v=${1#*_}; v=${v%_amd64.deb}
    printf '%s\n' "$v" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(~[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$' || return 1
    [ "$1" = "${name}_${v}_amd64.deb" ] &&
    [ "$(dpkg-deb -f "$1" Package 2>/dev/null)" = "$name" ] &&
    [ "$(dpkg-deb -f "$1" Architecture 2>/dev/null)" = amd64 ] &&
    [ "$(dpkg-deb -f "$1" Version 2>/dev/null)" = "$v" ]
}
case $# in
  1) case "$1" in intel-graphics-installer_*|intel-graphics-assistant_*) ;; *) exit 1;; esac ;;
  2) case "$1:$2" in intel-graphics-installer_*:intel-graphics-assistant_*) ;; *) exit 1;; esac ;;
  *) exit 1;;
esac
version=${1#*_}; version=${version%_amd64.deb}
for artifact do
    valid "$artifact" || { echo 'Paquete nuevo inválido; dist se conserva.' >&2; exit 1; }
    [ "${artifact#*_}" = "${version}_amd64.deb" ] || exit 1
done
release_version=$(printf '%s' "$version" | tr '~' '-')
manifest="SHA256SUMS-$release_version"
tmp=$(mktemp .SHA256SUMS.XXXXXXXX); trap 'rm -f -- "$tmp"' EXIT
sha256sum "$@" > "$tmp"
chmod 0644 "$tmp"
mv -fT -- "$tmp" "$manifest"
