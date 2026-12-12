ARG GO_IMAGE=golang:1.27.5-bookworm
FROM ${GO_IMAGE} AS source
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY go.mod VERSION ./
COPY cmd ./cmd
COPY internal ./internal
COPY scripts ./scripts
COPY packaging ./packaging

FROM source AS quality
RUN ./scripts/quality.sh /reports

FROM scratch AS reports
COPY --from=quality /reports/ /

FROM quality AS release
RUN ./scripts/package.sh /out

FROM scratch AS artifacts
COPY --from=release /out/ /
