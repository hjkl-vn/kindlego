# syntax=docker/dockerfile:1

# The build stage runs on the host's platform and cross-compiles, so an
# arm64 image for the Pi builds quickly on an x86 laptop without emulation.
FROM --platform=$BUILDPLATFORM golang:1.26.10-alpine AS build
ARG TARGETOS TARGETARCH

RUN apk add --no-cache ca-certificates

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# timetzdata embeds the time zone database, since scratch has none.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -tags timetzdata -ldflags="-s -w" -o /out/server ./cmd/server

FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/server /server

ENV ADDR=:8080 \
    TZ=Asia/Ho_Chi_Minh \
    DATA_DIR=/data \
    TZ_NAME=Asia/Ho_Chi_Minh

# Non-root; the mounted data directory must be writable by this uid.
USER 65532:65532
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/server"]
