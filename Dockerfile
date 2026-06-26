FROM golang:1.26-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build -trimpath -ldflags="-s -w" -o /out/ai-visibility-scanner ./main.go

FROM debian:bookworm-slim

ARG APT_MIRROR=http://mirrors.tuna.tsinghua.edu.cn/debian
ARG APT_SECURITY_MIRROR=http://mirrors.tuna.tsinghua.edu.cn/debian-security

RUN set -eux; \
	printf 'Types: deb\nURIs: %s\nSuites: bookworm bookworm-updates\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\n\nTypes: deb\nURIs: %s\nSuites: bookworm-security\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\n' "$APT_MIRROR" "$APT_SECURITY_MIRROR" > /etc/apt/sources.list.d/debian.sources; \
	for attempt in 1 2 3; do \
		apt-get -o Acquire::Retries=5 update \
		&& apt-get -o Acquire::Retries=5 install -y --no-install-recommends \
			ca-certificates \
			chromium \
			fonts-noto-cjk \
			tzdata \
		&& break; \
		if [ "$attempt" = 3 ]; then exit 1; fi; \
		apt-get clean; \
		rm -rf /var/lib/apt/lists/* /var/cache/apt/archives/partial/*; \
		sleep 5; \
	done; \
	rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /out/ai-visibility-scanner /usr/local/bin/ai-visibility-scanner

ENV GIN_MODE=release

EXPOSE 8080

CMD ["ai-visibility-scanner"]
