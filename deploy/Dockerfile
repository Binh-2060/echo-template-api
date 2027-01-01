# syntax=docker/dockerfile:1

# Build from the repository root. Always pass --platform linux/amd64, to match GOARCH below:
#   docker build --platform linux/amd64 -f deploy/Dockerfile -t echo-template-api .

# Build the executable
FROM golang:1.26.12-alpine AS builder

ENV CGO_ENABLED=0
ENV GOOS="linux"
ENV GOARCH="amd64"

WORKDIR /build

RUN apk add --no-cache tzdata

# Separate layer: modules are downloaded again only when go.mod or go.sum changes.
COPY go.mod go.sum ./
RUN go mod download

# Copy only the source folders. Never use "COPY . .": it would include .env and keys/.
COPY cmd ./cmd
COPY internal ./internal

RUN go build -ldflags "-s -w -extldflags '-static'" -installsuffix cgo -o /bin/echo-api cmd/api/main.go

# Runtime image. Alpine already includes the CA certificates.
FROM alpine:3.24 AS release

# Fixed user ID, so that the JWT key file on the server can be given to it.
RUN addgroup -S -g 10001 app && adduser -S -u 10001 -G app -H -s /sbin/nologin app

COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /bin/echo-api /bin/echo-api

USER app:app

ENTRYPOINT ["/bin/echo-api"]
