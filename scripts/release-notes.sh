#!/usr/bin/env bash
set -euo pipefail
version=${1:?Usage: release-notes.sh VERSION [CHANGELOG]}
changelog=${2:-CHANGELOG.md}
[[ $version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$ ]] || exit 2
found=0
while IFS= read -r line || [[ -n $line ]]; do
    if [[ $line == '## '* ]]; then
        if (( found )); then break; fi
        if [[ $line == "## $version" || $line == "## v$version" ]]; then
            found=1
            printf '## v%s\n' "$version"
        fi
    elif (( found )); then
        printf '%s\n' "$line"
    fi
done < "$changelog"
(( found )) || { echo "Missing changelog section for $version" >&2; exit 1; }
