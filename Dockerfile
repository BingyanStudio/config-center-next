FROM golang:alpine AS builder
WORKDIR /usr/src
# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN go build -o app ./main.go

FROM alpine:latest
RUN apk add --no-cache tzdata
ENV TZ=Asia/Shanghai
COPY --from=builder /usr/src/app /app
RUN mkdir /env
WORKDIR /env
ENTRYPOINT ["/app"]
