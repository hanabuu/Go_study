FROM golang:1.23-bookworm AS builder

WORKDIR /src

# Prime module cache when app/go.mod/go.sum exists.
COPY . .
RUN mkdir -p /go/pkg
RUN if [ -f app/go.mod ]; then cd app && go mod download; fi


FROM builder AS prod-builder

# Build a production binary from app directory.
ARG APP_DIR=/src/app
ARG APP_ENTRY=.
RUN if [ -f "${APP_DIR}/go.mod" ]; then cd "${APP_DIR}" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app ${APP_ENTRY}; else echo "app/go.mod not found" && exit 1; fi


FROM gcr.io/distroless/static-debian12 AS runtime

WORKDIR /app
COPY --from=prod-builder /out/app /app/app

# Typical web server port.
EXPOSE 8080

USER nonroot:nonroot
ENTRYPOINT ["/app/app"]


FROM golang:1.23-bookworm AS dev

# Basic tools for development and debugging.
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git curl sqlite3 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace

# Reuse downloaded module cache from builder to reduce startup/build time.
COPY --from=builder /go/pkg /go/pkg

# Typical web server port.
EXPOSE 8080

# Keep container alive for iterative development.
CMD ["bash", "-c", "go version && sleep infinity"]