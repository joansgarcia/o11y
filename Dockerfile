# The o11y image, with two ways in:
#
#   docker build .                     compiles the UI and the binary from the
#                                      source in the context (the last stage).
#   docker build --target release ...  copies in a binary already built, at
#                                      $TARGETPLATFORM/o11y in the context.
#
# GoReleaser (see .goreleaser.yaml) and scripts/smoke_test.sh use release:
# their context holds the binaries and no source, and BuildKit builds only the
# stages the target needs.

# The UI build in ui/build/, which the ui tag embeds. It runs on the build
# platform: its output is the same for every target.
FROM --platform=$BUILDPLATFORM node:24-alpine AS ui
WORKDIR /src
RUN corepack enable
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm fetch
COPY . .
RUN pnpm install --offline --frozen-lockfile --filter @geto11y/ui \
	&& pnpm --filter @geto11y/ui build

# The binary, cross-compiled on the build platform for the target one.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui /src/ui/build ui/build
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -tags ui -trimpath \
	-ldflags "-s -w -X main.version=$VERSION" -o /out/o11y .

FROM gcr.io/distroless/static-debian12:nonroot AS base

# /data takes the owner of /home/nonroot, an empty directory of the nonroot
# user, so a new named volume on /data inherits an owner the server can write
# as.
COPY --from=gcr.io/distroless/static-debian12:nonroot --chown=65532:65532 /home/nonroot /data
VOLUME /data
EXPOSE 8090

# An env variable rather than a flag of serve, so that healthcheck, which
# reads the same O11Y_HTTP, probes the address the server listens on.
ENV O11Y_HTTP=0.0.0.0:8090

HEALTHCHECK --start-period=60s CMD ["/o11y", "healthcheck"]

ENTRYPOINT ["/o11y"]
CMD ["serve", "--dir=/data"]

FROM base AS release
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/o11y /o11y

FROM base
COPY --from=source /out/o11y /o11y
