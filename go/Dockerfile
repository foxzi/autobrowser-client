# Build the static Go binary
FROM --platform=$BUILDPLATFORM golang:1.25 AS build

ARG TARGETOS=linux
ARG TARGETARCH
# Release builds pass the tag version; the default is the one in internal/cli/cli.go
ARG VERSION=0.7.1

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags "-s -w -X github.com/foxzi/autobrowser-client/go/internal/cli.Version=${VERSION}" \
    -o /out/autobrowser ./cmd/autobrowser

FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    # Docker's default seccomp profile leaves Chromium no usable sandbox;
    # set it to true when running with --security-opt seccomp=unconfined
    AUTOBROWSER_BROWSER_SANDBOX=false \
    # clearcote is pre-downloaded for amd64 and arm64
    AUTOBROWSER_BROWSER_ENGINE=clearcote \
    AUTOBROWSER_PROFILE_DIR=/data/profiles

# Browser runtime libraries (Chromium)
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    libasound2t64 \
    libatk-bridge2.0-0 \
    libatk1.0-0 \
    libcups2 \
    libdbus-1-3 \
    libdrm2 \
    libgbm1 \
    libgtk-3-0 \
    libnspr4 \
    libnss3 \
    libpango-1.0-0 \
    libx11-6 \
    libxcomposite1 \
    libxdamage1 \
    libxext6 \
    libxfixes3 \
    libxkbcommon0 \
    libxrandr2 \
    libxshmfence1 \
    libxss1 \
    xdg-utils \
    fonts-liberation \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd -r browser && useradd -r -g browser -m -d /home/browser browser \
    && mkdir -p /app /data/profiles /data/tmp && chown -R browser:browser /app /data

COPY --from=build /out/autobrowser /usr/local/bin/autobrowser

USER browser
WORKDIR /app

# Pre-download the pinned clearcote build
# (lands in /home/browser/.autobrowser/browsers/, linux x64 and arm64).
# SOCKS5/HTTP proxies go through the built-in relay, socks2http is not needed;
# the GeoIP database is fetched on first use into /home/browser/.cloakbrowser/geoip/
RUN autobrowser install

VOLUME ["/data/profiles"]

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
    CMD curl -sf http://127.0.0.1:8080/health || exit 1

ENTRYPOINT ["autobrowser"]
CMD ["serve", "--host", "0.0.0.0", "--port", "8080"]
