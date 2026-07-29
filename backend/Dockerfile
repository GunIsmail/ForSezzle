# Build the binary in one image and ship it in another, so the final image does
# not carry the Go toolchain or the source code around.
FROM golang:1.26-alpine AS build

WORKDIR /src

# Copy the module files on their own first. Docker caches this layer, so the
# dependency step only reruns when go.mod changes, not on every source edit.
COPY go.mod ./
RUN go mod download

COPY . .

# Run the tests as part of the build, so a broken image cannot be produced.
RUN go vet ./... && go test ./...

# CGO_ENABLED=0 produces a static binary with no libc dependency, which is what
# lets the final image be this small. -trimpath keeps build paths out of it and
# -s -w drop the debug symbols.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /calculator ./cmd/server

# Alpine rather than scratch or distroless: it brings a busybox wget, which is
# what the container healthcheck needs. The cost is about 8 MB.
FROM alpine:3.21

# Certificates are not needed today, but a service with no user is a service
# running as root, so an unprivileged one is created.
RUN adduser --disabled-password --gecos "" --uid 10001 calculator

COPY --from=build /calculator /usr/local/bin/calculator

USER calculator

# Matches the PORT default in internal/config.
EXPOSE 8080

# Reports unhealthy until the API answers, which is what lets the frontend wait
# for a backend that is actually ready instead of one that has merely started.
HEALTHCHECK --interval=10s --timeout=3s --start-period=3s --retries=5 \
    CMD wget --quiet --spider http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/calculator"]
