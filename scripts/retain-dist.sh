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
valid "$current" || { echo 'Paquete nuevo inválido; no se limpia dist.' >&2; exit 1; }
previous= previous_version=
for f in intel-graphics-assistant_*_amd64.deb; do
    [ "$f" != "$current" ] && valid "$f" || continue
    v=${f#intel-graphics-assistant_}; v=${v%_amd64.deb}
    if dpkg --compare-versions "$v" gt "$version"; then
        echo 'Compilación anterior a un paquete existente: se conserva dist sin podar.' >&2
        exit 0
    fi
    if [ -z "$previous" ] || dpkg --compare-versions "$v" gt "$previous_version"; then
        previous=$f; previous_version=$v
    fi
done
# Prepare the manifest for both retained packages before deleting anything.
tmp=$(mktemp .SHA256SUMS.XXXXXXXX); trap 'rm -f -- "$tmp"' EXIT
if [ -n "$previous" ]; then sha256sum "$current" "$previous" > "$tmp"; else sha256sum "$current" > "$tmp"; fi
for f in intel-graphics-assistant_*_amd64.deb; do
    [ "$f" != "$current" ] && [ "$f" != "$previous" ] && valid "$f" || continue
    rm -- "$f"
    printf 'Paquete obsoleto retirado: %s\n' "$f"
done
chmod 0644 "$tmp"; mv -f -- "$tmp" SHA256SUMS
