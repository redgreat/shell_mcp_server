# syntax=docker/dockerfile:1.7
FROM node:22-alpine AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit
COPY web/ ./
RUN npm run build

FROM golang:1.23-alpine AS go-builder
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X github.com/redgreat/shell_mcp_server/internal/config.Version=${VERSION} -X github.com/redgreat/shell_mcp_server/internal/config.Commit=${COMMIT} -X github.com/redgreat/shell_mcp_server/internal/config.BuildTime=${BUILD_TIME}" \
    -o /out/shell_mcp_server ./cmd/server

FROM alpine:3.22
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown
LABEL org.opencontainers.image.title="Shell MCP Server" \
      org.opencontainers.image.description="Linux SSH/Shell unified MCP management server" \
      org.opencontainers.image.version="$VERSION" \
      org.opencontainers.image.revision="$COMMIT" \
      org.opencontainers.image.created="$BUILD_TIME"
RUN apk add --no-cache ca-certificates tzdata openssh-client wget
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=go-builder /out/shell_mcp_server ./shell_mcp_server
COPY --from=web-builder /src/web/dist ./web/dist
RUN mkdir -p /app/configs /app/logs /app/data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["./shell_mcp_server"]
