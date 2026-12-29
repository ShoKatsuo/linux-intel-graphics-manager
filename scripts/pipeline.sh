#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
PROJECT=${PROJECT_DIR:-/project}
DIST=${DIST_DIR:-/output/dist}
REPORTS=${REPORTS_DIR:-/output/reports}
OWNER=$(stat -c '%u' "$PROJECT")
GROUP=$(stat -c '%g' "$PROJECT")

copy_output() {
    install -m 0644 -o "$OWNER" -g "$GROUP" "$1" "$2"
}

prepare_dir() {
    mkdir -p "$1"
    chown "$OWNER:$GROUP" "$1"
}

case "${1:-build}" in
    build)
        prepare_dir "$DIST"
        prepare_dir "$REPORTS"
        WORK=$(mktemp -d)
        mkdir "$WORK/reports" "$WORK/dist"
        finish() {
            result=$?
            trap - EXIT
            set +e
            for report in "$WORK/reports/"*; do
                [ -f "$report" ] || continue
                copy_output "$report" "$REPORTS/" || result=1
            done
            if [ "$result" -eq 0 ]; then
                printf 'success\n' > "$WORK/status"
            else
                printf 'failed\n' > "$WORK/status"
            fi
            copy_output "$WORK/status" "$REPORTS/build-status.txt" || result=1
            rm -rf -- "$WORK"
            exit "$result"
        }
        trap finish EXIT
        for name in tests.json coverage.out coverage-summary.txt race.txt toolchain.txt source.sha256 build-packages.tsv go-dependencies.txt; do
            rm -f -- "$REPORTS/$name"
        done
        printf 'running\n' > "$WORK/status"
        copy_output "$WORK/status" "$REPORTS/build-status.txt"
        ./scripts/quality.sh "$WORK/reports"
        dpkg-query -W -f='${binary:Package}\t${Version}\n' > "$WORK/reports/build-packages.tsv"
        go list -deps ./cmd/installer ./cmd/manager > "$WORK/reports/go-dependencies.txt"
        ./scripts/package.sh "$WORK/dist"
        {
            find cmd internal scripts packaging docs/legal -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum
            sha256sum VERSION go.mod sonar-project.properties LICENSE NOTICE ACKNOWLEDGEMENTS.md Dockerfile
        } > "$WORK/reports/source.sha256"
        (cd "$PROJECT" && sha256sum -c "$WORK/reports/source.sha256" >/dev/null)
        manifest="SHA256SUMS-$(cat VERSION)"
        (cd "$WORK/dist" && sha256sum -c "$manifest")
        # Serialize publishing; preserve every previously published package.
        exec 9>"$DIST/.publish.lock"
        flock -x 9
        for artifact in "$WORK/dist/"*.deb "$WORK/dist/BUILD-TOOLCHAIN.txt"; do
            target="$DIST/${artifact##*/}"
            pending=$(mktemp "$DIST/.publish-XXXXXXXX")
            if ! copy_output "$artifact" "$pending" || ! mv -f -- "$pending" "$target"; then
                rm -f -- "$pending"; exit 1
            fi
        done
        deb_version=$(tr '-' '~' < VERSION)
        ./scripts/retain-dist.sh "$DIST" "intel-graphics-installer_${deb_version}_amd64.deb" "intel-graphics-assistant_${deb_version}_amd64.deb"
        chown "$OWNER:$GROUP" "$DIST/$manifest"
        printf '\nPaquete y reportes generados correctamente.\n'
        ;;
    release)
        printf '%s\n' 'Public release blocked: artifact-level legal and security review is incomplete.' >&2
        exit 1
        ;;
    *) printf 'Modo desconocido: %s\n' "$1" >&2; exit 2 ;;
esac
