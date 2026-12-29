#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
cc -std=c11 -Wall -Wextra -Werror -O2 packaging/compute-probe.c -o "$work/compute-probe" -ldl
cc -shared -fPIC -Wall -Wextra -Werror packaging/testdata/level-zero-mock.c -o "$work/libze_loader.so.1"
# Exercise the native transfer code with an isolated fake loader, never a real GPU.
env -u MOCK_CORRUPT LD_LIBRARY_PATH="$work" "$work/compute-probe" --memory > "$work/pass.log"
grep -q '^LEVEL_ZERO_MEMORY PASS 16777216 ' "$work/pass.log"
MOCK_CORRUPT=1 LD_LIBRARY_PATH="$work" "$work/compute-probe" --memory > "$work/fail.log"
grep -q '^LEVEL_ZERO_MEMORY FAIL data mismatch' "$work/fail.log"
if grep -q '^LEVEL_ZERO_MEMORY PASS ' "$work/fail.log"; then exit 1; fi
env -u MOCK_KERNEL_CORRUPT LD_LIBRARY_PATH="$work" "$work/compute-probe" --level-zero-kernel > "$work/kernel-pass.log"
grep -q '^LEVEL_ZERO_KERNEL PASS 512 ' "$work/kernel-pass.log"
MOCK_KERNEL_CORRUPT=1 LD_LIBRARY_PATH="$work" "$work/compute-probe" --level-zero-kernel > "$work/kernel-fail.log"
grep -q '^LEVEL_ZERO_KERNEL FAIL kernel result mismatch' "$work/kernel-fail.log"
if grep -q '^LEVEL_ZERO_KERNEL PASS ' "$work/kernel-fail.log"; then exit 1; fi
cc -std=c11 -Wall -Wextra -Werror -O2 packaging/render-probe.c -o "$work/render-probe" -ldl
if "$work/render-probe" /dev/null; then exit 1; fi
cc -std=c11 -Wall -Wextra -Werror -O2 packaging/testdata/dump-kernel.c -o "$work/dump-kernel" -ldl
"$work/dump-kernel" > "$work/kernel.spv"
if command -v spirv-val >/dev/null 2>&1; then
    spirv-val --target-env opencl1.2 "$work/kernel.spv"
else
    printf '%s\n' 'SPIR-V validator unavailable (required in the Docker quality pipeline).' >&2
fi
printf '%s\n' 'Native probe mock checks passed.'
