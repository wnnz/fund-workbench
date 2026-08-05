FROM node:22-alpine AS frontend-build

WORKDIR /src/frontend
RUN corepack enable
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm build

FROM golang:1.26-alpine AS backend-build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY backend/ ./backend/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/fundanalysis ./backend/cmd/server

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S fundanalysis \
    && adduser -S -G fundanalysis fundanalysis

WORKDIR /app
COPY --from=backend-build /out/fundanalysis /app/fundanalysis
COPY --from=frontend-build /src/frontend/dist /app/frontend/dist

ENV APP_HOST=0.0.0.0 \
    APP_PORT=50007 \
    FRONTEND_DIST=/app/frontend/dist

USER fundanalysis
EXPOSE 50007

HEALTHCHECK --interval=10s --timeout=5s --start-period=20s --retries=6 \
    CMD wget -q -O /dev/null http://127.0.0.1:50007/api/health || exit 1

ENTRYPOINT ["/app/fundanalysis"]
