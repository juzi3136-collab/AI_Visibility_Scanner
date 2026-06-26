# syntax=docker/dockerfile:1

FROM golang:1.26-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/ai-visibility-scanner ./main.go

FROM debian:bookworm-slim

RUN apt-get update \
	&& apt-get install -y --no-install-recommends \
		ca-certificates \
		chromium \
		fonts-noto-cjk \
		tzdata \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /out/ai-visibility-scanner /usr/local/bin/ai-visibility-scanner

ENV GIN_MODE=release

EXPOSE 8080

CMD ["ai-visibility-scanner"]
