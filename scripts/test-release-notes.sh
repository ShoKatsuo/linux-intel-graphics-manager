#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
cat > "$work/changelog" <<'NOTES'
# Changelog

## 2.4.0

### Added

- New diagnostic.

### Notes

- Example note.

## 2.3.0

### Notes

- No changes listed.
NOTES
bash scripts/prepare-release-notes.sh 2.4.0 v2.4.0 "$work/changelog" > "$work/notes"
grep -Fxq '## v2.4.0' "$work/notes"
grep -Fxq -- '- New diagnostic.' "$work/notes"
! grep -q '2.3.0' "$work/notes" || exit 1
for test_case in '2.4.0 v2.3.0' '2.3.0 v2.3.0' '2.2.0 v2.2.0'; do
    read -r ver tag <<< "$test_case"
    if bash scripts/prepare-release-notes.sh "$ver" "$tag" "$work/changelog" >/dev/null 2>&1; then exit 1; fi
done
printf '%s\n' 'Release notes checks passed.'
