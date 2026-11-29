FROM docker.io/library/node:24-alpine AS frontend
WORKDIR /usr/src/frontend
RUN corepack enable
COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm build

FROM golang:alpine AS builder
WORKDIR /usr/src
# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/
RUN go build -o app ./cmd

FROM alpine:latest
RUN apk add --no-cache tzdata
ENV TZ=Asia/Shanghai
COPY --from=builder /usr/src/app /app
COPY --from=frontend /usr/src/frontend/build/client/ /web/
RUN mkdir /env
WORKDIR /env
ENTRYPOINT ["/app"]
