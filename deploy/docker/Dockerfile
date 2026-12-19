FROM node:22-bookworm AS web
WORKDIR /build
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-bookworm AS backend
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=1 go build -trimpath -o /out/netconfigd ./cmd/netconfigd

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && rm -rf /var/lib/apt/lists/* && useradd --system --home /var/lib/netconfig --create-home netconfig
COPY --from=backend /out/netconfigd /usr/local/bin/netconfigd
COPY --from=web /build/dist /opt/netconfig/web
ARG NETCONFIG_VERSION=dev
RUN printf '%s\n' "$NETCONFIG_VERSION" > /opt/netconfig/web/version.txt
RUN mkdir -p /var/lib/netconfig/data && chown -R netconfig:netconfig /var/lib/netconfig
USER netconfig
WORKDIR /opt/netconfig
ENV NETCONFIG_DSN=file:/var/lib/netconfig/netconfig.db NETCONFIG_DATA_ROOT=/var/lib/netconfig/data NETCONFIG_HTTP_ADDR=:8080 NETCONFIG_WEB_ROOT=/opt/netconfig/web NETCONFIG_STORAGE_CONFIG=/var/lib/netconfig/storage.json
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/netconfigd"]
