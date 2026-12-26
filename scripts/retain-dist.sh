#!/bin/sh
# Called under the output lock, only after a new package has been verified and published.
set -eu
cd "$1"
current=$2
version=${current#intel-graphics-assistant_}; version=${version%_amd64.deb}
valid(){
    [ -f "$1" ] && [ ! -L "$1" ] || return 1
    v=${1#intel-graphics-assistant_}; v=${v%_amd64.deb}
    printf '%s\n' "$v" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(~[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$' || return 1
    [ "$(dpkg-deb -f "$1" Package 2>/dev/null)" = intel-graphics-assistant ] &&
    [ "$(dpkg-deb -f "$1" Architecture 2>/dev/null)" = amd64 ] &&
    [ "$(dpkg-deb -f "$1" Version 2>/dev/null)" = "$v" ]
}
valid "$current" || { echo 'Paquete nuevo inválido; dist se conserva.' >&2; exit 1; }
# The published packages are user-owned deliverables, not build cache.
# Recompute checksums for every verified project package, without removing anything.
tmp=$(mktemp .SHA256SUMS.XXXXXXXX); trap 'rm -f -- "$tmp"' EXIT
for f in intel-graphics-assistant_*_amd64.deb; do
    valid "$f" || continue
    sha256sum "$f" >> "$tmp"
done
chmod 0644 "$tmp"; mv -f -- "$tmp" SHA256SUMS
