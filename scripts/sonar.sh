#!/bin/sh
set -eu
cd /project
: "${SONAR_HOST_URL:?Configura SONAR_HOST_URL}"
: "${SONAR_TOKEN:?Configura SONAR_TOKEN}"
[ "$(cat reports/build-status.txt)" = success ]
sha256sum -c reports/source.sha256 >/dev/null
sonar-scanner -Dsonar.projectVersion="$(cat VERSION)" \
    -Dsonar.working.directory=/tmp/sonar-work \
    -Dsonar.qualitygate.wait=true
