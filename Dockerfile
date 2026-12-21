FROM --platform=$BUILDPLATFORM node:24-bookworm-slim AS ui
WORKDIR /app
COPY web/package*.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY web/ .
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui /app/dist ./web/dist
RUN scripts/notices.sh
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags="-s -w -X main.version=$VERSION" -o /waystone . && mkdir /data

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/bochlab/waystone"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /usr/share/doc/ca-certificates/copyright /usr/share/doc/ca-certificates/copyright
COPY --from=build --chown=65532:65532 --chmod=0700 /data /data
COPY --from=build /waystone /waystone
USER 65532:65532
ENV WAYSTONE_DATA=/data TMPDIR=/data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/waystone", "healthcheck"]
ENTRYPOINT ["/waystone"]
