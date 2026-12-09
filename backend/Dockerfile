# The TPC+ API and its admin tool, as two static binaries on a distroless
# image: no shell, no package manager, not root.
#
# Build from backend/:  docker build -t tpcplus-api .

FROM golang:1.27.4-trixie AS build
WORKDIR /src

# Dependencies first, so code changes do not re-download them.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/admin ./cmd/admin \
 && mkdir -p /out/data

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/api /out/admin /
# A named volume mounted here starts with this owner, the nonroot user.
COPY --from=build --chown=65532:65532 /out/data /data

ENV TPCPLUS_ADDR=:8080 \
    TPCPLUS_DATA_DIR=/data
VOLUME /data
EXPOSE 8080
USER nonroot:nonroot

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 CMD ["/api", "healthcheck"]
ENTRYPOINT ["/api"]
