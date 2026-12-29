#!/usr/bin/env bash
set -euo pipefail
dir=$(cd -- "$(dirname -- "$0")" && pwd)
version=${1:?Usage: prepare-release-notes.sh VERSION TAG [CHANGELOG]}
tag=${2:?Missing tag}
changelog=${3:-CHANGELOG.md}
if [[ $tag != "v$version" ]]; then
    printf 'Tag mismatch: expected v%s, received %s\n' "$version" "$tag" >&2
    exit 1
fi
notes=$(bash "$dir/release-notes.sh" "$version" "$changelog")
# Sections without changes may be omitted; require at least one actual change.
section=; has_change=0
while IFS= read -r line; do
    case "$line" in
        '### Added'|'### Changed'|'### Fixed'|'### Removed'|'### Security'|'### Deprecated') section=change ;;
        '### '*) section=other ;;
        '- '*|'* '*) if [[ $section == change && ${#line} -gt 2 ]]; then has_change=1; fi ;;
    esac
done <<< "$notes"
if (( ! has_change )); then
    printf 'No change entries found for %s\n' "$version" >&2
    exit 1
fi
printf '%s\n' "$notes"
