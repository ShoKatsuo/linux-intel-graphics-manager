#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
OUT=${1:-reports}
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
UNFORMATTED=$(gofmt -l cmd internal)
if [ -n "$UNFORMATTED" ]; then
    printf 'Archivos sin formato gofmt:\n%s\n' "$UNFORMATTED" >&2
    exit 1
fi
# Validate the bundled interface in the build container, never on the host.
for source in internal/presentation/assets/*/*.js; do
    node --check "$source"
done
node scripts/test-installer-maintenance.js
cc -std=c11 -Wall -Wextra -Werror -fsyntax-only packaging/compute-probe.c
cc -std=c11 -Wall -Wextra -Werror -fsyntax-only packaging/render-probe.c
command -v spirv-val >/dev/null || { echo "Missing build dependency: spirv-tools" >&2; exit 1; }
./scripts/test-native-probes.sh
bash -n packaging/global/global-graphics
bash packaging/global/global-graphics self-test
bash -n packaging/global/global-media
bash packaging/global/global-media self-test
./scripts/test-retention.sh
./scripts/test-package-split.sh
./scripts/test-release-notes.sh
go vet ./...
if ! go test -count=1 -json -covermode=atomic -coverpkg=./internal/... -coverprofile="$OUT/coverage.out" ./... > "$OUT/tests.json"; then
    cat "$OUT/tests.json" >&2
    exit 1
fi
go tool cover -func="$OUT/coverage.out" > "$OUT/coverage-summary.txt"
CGO_ENABLED=1 go test -race -count=1 ./... > "$OUT/race.txt" 2>&1 || { cat "$OUT/race.txt" >&2; exit 1; }
go version > "$OUT/toolchain.txt"
tail -1 "$OUT/coverage-summary.txt"
cat "$OUT/race.txt"
