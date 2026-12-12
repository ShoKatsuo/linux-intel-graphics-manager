ARG GO_IMAGE=golang:1.27.5-bookworm
FROM ${GO_IMAGE} AS source
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY go.mod VERSION sonar-project.properties ./
COPY cmd ./cmd
COPY internal ./internal
COPY scripts ./scripts
COPY packaging ./packaging
