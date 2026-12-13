#!/usr/bin/env bash
set -euo pipefail
# Native Blender only; never install foreign packages into the system.
fail(){ printf 'ERROR: %s\n' "$*" >&2; exit 1; }
MODE=${1:-repair}
case "$MODE" in check|repair|launch) ;; *) fail 'Uso: bash blender-oneapi.sh [repair|check|launch] [ruta al Blender nativo]';; esac
if (( $# )); then shift; fi
ROOT=${INTEL_COMPUTE_ROOT:-$HOME/.local/opt/intel-compute-runtime/26.14.37833.4}
LOADER_VERSION=1.36.0
LOADER_PARENT="$HOME/.local/opt/intel-level-zero"
LOADER_ROOT="$LOADER_PARENT/$LOADER_VERSION"
LOADER_SHA=bf1b5e53442cbc062ef1805da0bb5b67e730e779cec8e3a9092e12c734fc726c
ASSET=libze1_1.36.0+u22.04_amd64.deb
URL="https://github.com/oneapi-src/level-zero/releases/download/v$LOADER_VERSION/$ASSET"
[[ -d "$ROOT/usr" ]] || fail "Runtime local no encontrado: $ROOT"
DRIVER=$(find "$ROOT/usr" -name libze_intel_gpu.so.1 -print -quit)
[[ -n "$DRIVER" && -f "$DRIVER" ]] || fail 'Falta libze_intel_gpu.so.1'
LIBS=()
while IFS= read -r -d '' dir; do LIBS+=("$dir"); done < <(find "$ROOT/usr" \( -type f -o -type l \) -name '*.so*' -printf '%h\0' | sort -zu)
(( ${#LIBS[@]} )) || fail 'No hay bibliotecas locales'
BASE_LIBS=$(IFS=:; printf '%s' "${LIBS[*]}")
BLENDER=${1:-}
if [[ -z "$BLENDER" ]]; then
    for candidate in /usr/bin/blender /usr/local/bin/blender "$HOME"/.local/opt/blender*/blender "$HOME"/opt/blender*/blender /opt/blender*/blender "$HOME"/Downloads/blender*/blender; do
        [[ -x "$candidate" ]] || continue
        if [[ $(head -c 4 -- "$candidate") == $'\x7fELF' ]]; then BLENDER=$candidate; break; fi
    done
fi
[[ -n "$BLENDER" && -x "$BLENDER" ]] || fail 'Indica la ruta al ejecutable nativo de Blender, no el lanzador Linyaps.'
BLENDER=$(realpath -- "$BLENDER")
[[ $(head -c 4 -- "$BLENDER") == $'\x7fELF' ]] || fail 'No es un ejecutable ELF nativo. Linyaps puede aislar el runtime del host.'
WORK=$(mktemp -d)
STAGE=''
trap '[[ -z "$STAGE" ]] || rm -rf -- "$STAGE"; rm -rf -- "$WORK"' EXIT
export ZE_ENABLE_ALT_DRIVERS="$DRIVER" ZEL_ALT_DRIVERS="$DRIVER"
unset LD_PRELOAD ZE_AFFINITY_MASK ONEAPI_DEVICE_SELECTOR SYCL_DEVICE_FILTER UR_ADAPTERS_FORCE_LOAD
export LC_ALL=C.UTF-8
PROBE="import bpy; p=bpy.context.preferences.addons['cycles'].preferences; p.compute_device_type='ONEAPI'; p.refresh_devices(); devices=[d for d in p.devices if d.type=='ONEAPI']; print('ONEAPI_DEVICES:', [(d.name,d.id) for d in devices],flush=True); assert devices, 'No compatible oneAPI GPU'; print('ONEAPI_PROBE_OK',flush=True)"
set_loader(){
    local root=${1:-} loader
    export LD_LIBRARY_PATH="$BASE_LIBS"
    if [[ -n "$root" ]]; then
        loader=$(find "$root" -name libze_loader.so.1 -print -quit)
        [[ -n "$loader" && -f "$loader" ]] || return 1
        export LD_LIBRARY_PATH="$(dirname "$loader"):$BASE_LIBS"
    fi
}
probe(){
    ldd "$DRIVER" > "$WORK/ldd" 2>&1 || { cat "$WORK/ldd"; return 1; }
    if grep -E 'not found|version .* not found' "$WORK/ldd"; then return 1; fi
    printf 'Comprobando Cycles (sin guardar preferencias)…\n'
    timeout 120 env UR_LOG_LOADER=level:info ZE_ENABLE_LOADER_DEBUG_TRACE=1 "$BLENDER" --background --factory-startup --python-exit-code 23 --python-expr "$PROBE" > "$WORK/cycles" 2>&1 && grep -Fxq ONEAPI_PROBE_OK "$WORK/cycles"
}
show_failure(){
    [[ ! -f "$WORK/cycles" ]] || cat "$WORK/cycles"
    local adapter
    while IFS= read -r -d '' adapter; do
        printf '\nDependencias de %s\n' "$adapter"
        ldd "$adapter" 2>&1 || true
    done < <(find "$(dirname "$BLENDER")/lib" -maxdepth 2 -name 'libur_adapter_level_zero*.so*' -type f -print0 2>/dev/null || true)
}
printf '\nBlender: %s\nRuntime: %s\nDriver: %s\n' "$BLENDER" "$ROOT" "$DRIVER"
set_loader ''
if [[ -f "$LOADER_ROOT/.validated" ]] && [[ $(cat "$LOADER_ROOT/.validated") == "$LOADER_SHA" ]]; then
    set_loader "$LOADER_ROOT" || fail 'El loader local validado está incompleto.'
    printf 'Loader local: %s\n' "$LOADER_VERSION"
else
    printf 'Loader del sistema o del runtime existente.\n'
    ldconfig -p | grep 'libze_loader.so.1' || true
fi
if [[ "$MODE" == launch ]]; then
    printf 'Abriendo Blender con el runtime local. Selecciona oneAPI en Preferencias > Sistema.\n'
    rm -rf -- "$WORK"; trap - EXIT
    exec "$BLENDER"
fi
if ! probe; then
    if [[ "$MODE" != repair || -e "$LOADER_ROOT" || -L "$LOADER_ROOT" ]]; then
        show_failure; fail 'Cycles no confirmó una GPU oneAPI; no se modificó el sistema.'
    fi
    printf '\nProbando Level Zero Loader %s en una instalación aislada.\n' "$LOADER_VERSION"
    command -v curl >/dev/null || fail 'Falta curl'
    curl --fail --show-error --location --proto '=https' --proto-redir '=https' --connect-timeout 15 --max-time 120 --retry 2 -o "$WORK/$ASSET" "$URL"
    printf '%s  %s\n' "$LOADER_SHA" "$WORK/$ASSET" | sha256sum -c -
    [[ $(dpkg-deb -f "$WORK/$ASSET" Package) == libze1 && $(dpkg-deb -f "$WORK/$ASSET" Architecture) == amd64 ]] || fail 'Paquete no esperado'
    mkdir -p "$LOADER_PARENT"
    STAGE=$(mktemp -d "$LOADER_PARENT/.candidate-XXXXXX")
    dpkg-deb -x "$WORK/$ASSET" "$STAGE"
    set_loader "$STAGE" || fail 'El paquete no contiene el loader esperado'
    LOADER=$(find "$STAGE" -name libze_loader.so.1 -print -quit)
    ldd "$LOADER" > "$WORK/loader-ldd" 2>&1 || { cat "$WORK/loader-ldd"; fail 'Loader incompatible'; }
    if grep -E 'not found|version .* not found' "$WORK/loader-ldd"; then fail 'Dependencias incompatibles del loader'; fi
    if ! probe; then show_failure; fail 'La actualización aislada no resolvió Cycles. Se retirará el candidato.'; fi
    printf '%s\n' "$LOADER_SHA" > "$STAGE/.validated"
    # Never overwrite an existing installation, including concurrent creations.
    mv -T --no-clobber "$STAGE" "$LOADER_ROOT"
    [[ ! -d "$STAGE" ]] || fail 'El destino apareció durante la prueba; no se sobrescribió.'
    STAGE=''
    printf 'Loader validado y conservado: %s\n' "$LOADER_ROOT"
fi
grep '^ONEAPI_DEVICES:' "$WORK/cycles" || true
printf '\nCorrecto: Cycles detectó al menos una GPU oneAPI. Esto no es todavía una prueba de renderizado.\n'
printf 'Para abrirlo con el mismo entorno: bash %q launch %q\n' "$0" "$BLENDER"
