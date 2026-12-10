# The image of a release, built by GoReleaser (see .goreleaser.yaml) from the
# binaries it has already built: it copies them in and compiles nothing.
FROM gcr.io/distroless/static-debian12:nonroot

ARG TARGETPLATFORM
COPY $TARGETPLATFORM/o11y /o11y

# /data takes the owner of /home/nonroot, an empty directory of the nonroot
# user, so a new named volume on /data inherits an owner the server can write
# as.
COPY --from=gcr.io/distroless/static-debian12:nonroot --chown=65532:65532 /home/nonroot /data
VOLUME /data
EXPOSE 8090

# An env variable rather than a flag of serve, so that healthcheck, which
# reads the same O11Y_HTTP, probes the address the server listens on.
ENV O11Y_HTTP=0.0.0.0:8090

# The base has no shell or curl, so the binary probes its own /api/health.
HEALTHCHECK CMD ["/o11y", "healthcheck"]

ENTRYPOINT ["/o11y"]
CMD ["serve", "--dir=/data"]
