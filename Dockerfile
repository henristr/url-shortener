FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/url-shortener ./ \
    && mkdir -p /out/data \
    && touch /out/data/.env

FROM alpine:3.22

WORKDIR /data
COPY --from=builder --chown=10001:10001 /out/data/ /data/
COPY --from=builder /out/url-shortener /usr/local/bin/url-shortener

VOLUME ["/data"]
EXPOSE 8001

USER 10001:10001
ENTRYPOINT ["/usr/local/bin/url-shortener"]
