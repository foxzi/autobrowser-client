FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PATH="/opt/venv/bin:${PATH}" \
    # Place patchright browsers in a shared, non-root location
    PLAYWRIGHT_BROWSERS_PATH=/opt/playwright-browsers \
    AUTOBROWSER_SOCKS2HTTP_BIN=/usr/local/bin/socks2http \
    # Docker's default seccomp profile leaves Chromium no usable sandbox;
    # set it to true when running with --security-opt seccomp=unconfined
    AUTOBROWSER_BROWSER_SANDBOX=false \
    # clearcote is pre-downloaded for amd64 and arm64; cloakbrowser needs a license key
    AUTOBROWSER_BROWSER_ENGINE=clearcote

# System deps + browser runtime libraries
RUN apt-get update && apt-get install -y --no-install-recommends \
    python3 \
    python3-pip \
    python3-venv \
    ca-certificates \
    curl \
    # Browser runtime dependencies (Chromium/Chrome)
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

# Create non-root user
RUN groupadd -r browser && useradd -r -g browser -m -d /home/browser browser

# Install socks2http relay binary for SOCKS5 proxy support
ARG SOCKS2HTTP_VERSION=v1.0.0
ARG TARGETARCH
RUN set -e; \
    bin="socks2http-linux-${TARGETARCH:-amd64}"; \
    url="https://github.com/foxzi/socks2http/releases/download/${SOCKS2HTTP_VERSION}/${bin}"; \
    cd /tmp; \
    curl -fsSL "$url" -o "$bin"; \
    curl -fsSL "$url.sha256" -o "$bin.sha256"; \
    sha256sum -c "$bin.sha256"; \
    install -m 0755 "$bin" /usr/local/bin/socks2http; \
    rm -f "$bin" "$bin.sha256"

# Python venv
RUN python3 -m venv /opt/venv

WORKDIR /app

# patchright drives patchright (default) and clearcote; the cloak extra adds
# cloakbrowser's GeoIP module (browser.geoip) and the cloakbrowser engine
COPY pyproject.toml README.md ./
COPY autobrowser_client ./autobrowser_client
COPY skills ./skills

RUN pip install --upgrade pip && pip install ".[cloak]"

# Pre-download patchright chrome into shared location (accessible by all users);
# Google Chrome has no Linux arm64 build, there the image has clearcote only
RUN if [ "${TARGETARCH:-amd64}" != "arm64" ]; then \
        patchright install chrome && chmod -R a+rX /opt/playwright-browsers; \
    fi

# Pre-download the pinned clearcote build as the browser user
# (lands in /home/browser/.autobrowser/browsers/, linux x64 and arm64)
RUN su browser -c "AUTOBROWSER_BROWSER_ENGINE=clearcote /opt/venv/bin/autobrowser install"

# The cloakbrowser binary is not pre-downloaded: cloakbrowser 0.8.1+ needs a
# license key (CLOAKBROWSER_LICENSE_KEY) and fetches it on first launch

# Create directories for profiles and data
RUN mkdir -p /data/profiles /data/tmp && chown -R browser:browser /data /app

# Switch to non-root user
USER browser

# Default volumes
VOLUME ["/data/profiles"]

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
    CMD curl -sf http://127.0.0.1:8080/health || exit 1

ENTRYPOINT ["autobrowser"]
CMD ["serve", "--host", "0.0.0.0", "--port", "8080"]
