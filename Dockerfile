ARG GO_IMAGE=golang:1.27.5-bookworm
FROM ${GO_IMAGE} AS source
WORKDIR /src
RUN apt-get update \
    && apt-get install -y --no-install-recommends libgtk-3-dev libwebkit2gtk-4.1-dev nodejs spirv-tools \
    && rm -rf /var/lib/apt/lists/*
ENV GOTOOLCHAIN=local
COPY go.mod VERSION sonar-project.properties LICENSE NOTICE ACKNOWLEDGEMENTS.md ./
COPY cmd ./cmd
COPY internal ./internal
COPY scripts ./scripts
COPY packaging ./packaging
COPY docs/legal ./docs/legal

COPY Dockerfile ./Dockerfile
