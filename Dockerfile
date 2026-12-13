# Pinned to the 2026-10-21 security release (CVE-2026-111497, CVE-2026-106069,
# CVE-2026-105483, CVE-2026-105482, and the medium fixes). The major-only tag
# `node:24-bookworm` is whatever the builder has cached, so a rebuild could ship
# the previous, vulnerable patch. Node is build-time only; the runtime image
# below does not contain it.
FROM node:24.22.1-bookworm AS webbuilder

WORKDIR /app
COPY web/next-app/package.json web/next-app/package-lock.json ./web/next-app/
RUN cd web/next-app && npm ci

COPY web/next-app ./web/next-app
# Stamp a unique service-worker version per image build so every deploy
# migrates clients off older caches (see public/sw.js). Without this, a
# static SW version lets browsers keep serving stale hashed JS forever.
# The grep guard fails the build loudly if the stamp pattern drifts.
RUN STAMP="build-$(date -u +%Y%m%dT%H%M%SZ)" && \
    sed -i "s/^const VERSION = '[^']*'/const VERSION = 'v2-${STAMP}'/" ./web/next-app/public/sw.js && \
    grep -q "^const VERSION = 'v2-build-[0-9]\{8\}T" ./web/next-app/public/sw.js
# Single-binary: same origin => relative fetches. Empty API base bakes fetch('/api/...') 
# which works on any Fly hostname (mathua.fly.dev, mathua-xxx.fly.dev). For a split
# deployment, set build arg NEXT_PUBLIC_API_URL=https://api.example.com
ARG NEXT_PUBLIC_API_URL=""
ARG NEXT_PUBLIC_PADDLE_CLIENT_TOKEN=""
ARG NEXT_PUBLIC_PADDLE_ENVIRONMENT="sandbox"
ARG NEXT_PUBLIC_TURNSTILE_SITE_KEY=""
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL
ENV NEXT_PUBLIC_PADDLE_CLIENT_TOKEN=$NEXT_PUBLIC_PADDLE_CLIENT_TOKEN
ENV NEXT_PUBLIC_PADDLE_ENVIRONMENT=$NEXT_PUBLIC_PADDLE_ENVIRONMENT
ENV NEXT_PUBLIC_TURNSTILE_SITE_KEY=$NEXT_PUBLIC_TURNSTILE_SITE_KEY
# This image serves the export and the API from one origin, so /api/* is correct.
ENV NEXT_PUBLIC_SAME_ORIGIN_API=1
RUN cd web/next-app && npm run build

FROM golang:1.27-bookworm AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc libc6-dev libsqlite3-dev && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 go build -o /mathua ./cmd/mathua

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    libsqlite3-0 ca-certificates curl tar python3 python3-venv poppler-utils tesseract-ocr tesseract-ocr-eng gosu && rm -rf /var/lib/apt/lists/*

# The API parses uploaded PDFs, grades SymPy input and holds the database, so it
# does not run as root. The entrypoint starts as root only long enough to take
# ownership of the mounted volume, then drops to this user with gosu. A bare
# USER directive cannot chown a Fly volume that arrived owned by root.
RUN groupadd --system mathua \
    && useradd --system --gid mathua --create-home --home-dir /home/mathua --shell /usr/sbin/nologin mathua \
    && mkdir -p /data \
    && chown mathua:mathua /data

# Litestream streams the SQLite WAL to S3-compatible storage. The binary is
# pinned by version and checksum so a release swap cannot change what
# production restores from. The entrypoint is a plain exec when no bucket is
# configured, so the backup path is opt-in.
ARG LITESTREAM_VERSION=0.3.13
ARG LITESTREAM_SHA256=eb75a3de5cab03875cdae9f5f539e6aedadd66607003d9b1e7a9077948818ba0
RUN curl -fsSL "https://github.com/benbjohnson/litestream/releases/download/v${LITESTREAM_VERSION}/litestream-v${LITESTREAM_VERSION}-linux-amd64.tar.gz" \
        -o /tmp/litestream.tar.gz \
    && echo "${LITESTREAM_SHA256}  /tmp/litestream.tar.gz" | sha256sum -c - \
    && tar -xzf /tmp/litestream.tar.gz -C /usr/local/bin litestream \
    && rm /tmp/litestream.tar.gz \
    && litestream version

# SymPy grading runtime. findSymPyService resolves ./grading/sympy_service.py
# from WORKDIR /app, and execs `python3`, so the venv must be first on PATH.
COPY grading/requirements.txt /app/grading/requirements.txt
RUN python3 -m venv /opt/venv \
    && /opt/venv/bin/pip install --no-cache-dir --disable-pip-version-check \
        -r /app/grading/requirements.txt
ENV PATH=/opt/venv/bin:$PATH

COPY --from=builder /mathua /mathua
COPY data/concepts/ /app/data/concepts/
COPY data/lessons/ /app/data/lessons/
COPY data/visualizations/ /app/data/visualizations/
# The lesson loader drops every visual whose type is not in this allowlist, and an
# absent file leaves the list empty. The image shipped without it, so production
# served lessons with no figures at all while every test passed. Fail the build
# rather than deploy a figure-less site again.
RUN test -s /app/data/visualizations/types.json
COPY data/courses.json /app/data/courses.json
COPY data/destinations.json /app/data/destinations.json
COPY --from=webbuilder /app/web/next-app/out /app/web/next-app/out
COPY grading/sympy_service.py /app/grading/sympy_service.py

# Build-time grading self-test: if SymPy cannot grade, the image does not build,
# so a broken grading runtime can never be deployed. `5^4` and `625` are
# equivalent but not string-equal, so this exercises the real equivalence path.
RUN printf '%s\n' '{"id":"1","expected":"5^4","answer":"625"}' \
      | python3 /app/grading/sympy_service.py \
      | grep -q '"correct": true'

COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
COPY litestream.yml /etc/litestream.yml
RUN chmod +x /usr/local/bin/docker-entrypoint.sh

WORKDIR /app
ENV PORT=8080
ENV HOME=/home/mathua
ENV DATABASE_URL=/data/mathua.db

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -fsS http://localhost:8080/api/health || exit 1

ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/mathua", "-serve", "-port", "8080"]
