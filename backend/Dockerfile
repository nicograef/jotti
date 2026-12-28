FROM golang:1.27-alpine AS builder

# The image tag names the Go minor; the go directive in go.mod names the patch.
ENV GOTOOLCHAIN=auto

WORKDIR /src

COPY . .

ARG VERSION=dev
# No `go mod download`: it would also fetch the large module trees of the tool directives.
RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  go build -ldflags "-X main.version=${VERSION}" -o /go/bin/jotti ./main.go

FROM alpine:3.25

RUN addgroup -S jotti && adduser -S -G jotti jotti

COPY --from=builder /go/bin/jotti /usr/local/bin/jotti

USER jotti

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=5 \
  CMD wget -qO- http://127.0.0.1:3000/health >/dev/null 2>&1

ENTRYPOINT [ "jotti" ]
