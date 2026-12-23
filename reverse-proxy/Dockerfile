# Custom image for the LAN stack (docker-compose.local.yml) and the
# self-hosted production stack (docker-compose.prod.yml). Bundles Caddy — built with
# the acme-dns DNS provider (DNS-01 wildcard certificates) and caddy-ratelimit (the
# public /api/ rate limit) — plus jotti-reverse-proxy as the entrypoint, which
# renders the Caddyfile and runs Caddy as a child, plus the app's static build,
# which Caddy serves itself.
# The jotti.rocks stack (docker-compose.rocks.yml) builds the `rocks` target, which
# adds the website and the static Caddyfile.rocks, and runs the bundled Caddy directly.
# The build context is the repository root; Dockerfile.dockerignore limits it.

# Node 26 ships no corepack; the pinned one installs the pnpm packageManager names
# and checks its sha512.
ARG COREPACK_VERSION=0.36.0

FROM caddy:2.11.9-builder AS caddy-builder

# Caddy 2.11.9 pins a smallstep release that links go-jose v3, which has reachable
# advisories and no fixed release; 0.31.0 links v4.
RUN xcaddy build \
  --with github.com/caddy-dns/acmedns@v0.7.0 \
  --with github.com/mholt/caddy-ratelimit@v0.1.0 \
  --replace github.com/smallstep/certificates=github.com/smallstep/certificates@v0.31.0

FROM golang:1.27-alpine AS proxy-builder

# The image tag names the Go minor; the go directive in go.mod names the patch.
ENV GOTOOLCHAIN=auto

WORKDIR /src
COPY reverse-proxy/go.mod reverse-proxy/go.sum ./
RUN go mod download
# Dockerfile.dockerignore lets only the Go sources through, packages included, without tests.
COPY reverse-proxy/ ./
RUN go build -o /go/bin/jotti-reverse-proxy .

FROM node:26-alpine AS app-builder
ARG COREPACK_VERSION

WORKDIR /app

COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./
RUN npm install -g "corepack@${COREPACK_VERSION}" && corepack enable \
  && pnpm install --frozen-lockfile

COPY frontend/ ./

# Das VERSION-Argument wird im RUN konsumiert, damit ein Versionswechsel die
# Build-Schicht invalidiert und nicht das alte Bundle im neuen Image landet.
ARG VERSION=dev
RUN VERSION="${VERSION}" pnpm build

FROM node:26-alpine AS website-builder
ARG COREPACK_VERSION

WORKDIR /app

COPY website/package.json website/pnpm-lock.yaml website/pnpm-workspace.yaml ./
RUN npm install -g "corepack@${COREPACK_VERSION}" && corepack enable \
  && pnpm install --frozen-lockfile

# Astro reads ../docs, ../TERMS.md and the Bon rasters relative to the project root (/app).
COPY website/ ./
COPY docs/ /docs/
COPY TERMS.md /
COPY backend/api/druck/bondruck/application/escpos/testdata/ /backend/api/druck/bondruck/application/escpos/testdata/
RUN pnpm build

FROM caddy:2.11.9 AS app

COPY --from=caddy-builder /usr/bin/caddy /usr/bin/caddy
COPY --from=proxy-builder /go/bin/jotti-reverse-proxy /usr/local/bin/jotti-reverse-proxy
COPY --from=app-builder /app/dist /srv/app

# Any 2xx or 3xx on port 80 proves Caddy answers. wget would follow the redirect into
# TLS and leave a helper process that nobody reaps.
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=5 \
  CMD printf 'GET / HTTP/1.0\r\n\r\n' | nc -w 2 127.0.0.1 80 | grep -qE '^HTTP/1.[01] [23][0-9][0-9]'

ENTRYPOINT [ "jotti-reverse-proxy" ]

FROM app AS rocks

COPY --from=website-builder /app/dist /srv/website
COPY reverse-proxy/Caddyfile.rocks /etc/caddy/Caddyfile
RUN caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile

ENTRYPOINT [ "caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile" ]

# The last stage is the default target: the self-hosted image, without the website.
FROM app
