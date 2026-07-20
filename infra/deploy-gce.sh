#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
INSTANCE="${GCE_INSTANCE:-snake-arena}"
ZONE="${GCE_ZONE:-asia-southeast1-b}"
BUILD_DIR="$(mktemp -d)"
trap 'rm -rf "$BUILD_DIR"' EXIT

cd "$ROOT_DIR/backend"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o "$BUILD_DIR/debate-hub" ./cmd/server

gcloud compute scp --zone "$ZONE" --tunnel-through-iap \
  "$BUILD_DIR/debate-hub" \
  "$ROOT_DIR/infra/debate-hub.service" \
  "$ROOT_DIR/infra/debate-hub.caddy" \
  "$INSTANCE:/tmp/"

gcloud compute ssh "$INSTANCE" --zone "$ZONE" --tunnel-through-iap --command='set -e
  id -u debate-hub >/dev/null 2>&1 || sudo useradd --system --home /var/lib/debate-hub --shell /usr/sbin/nologin debate-hub
  sudo install -d -o debate-hub -g debate-hub -m 0750 /opt/debate-hub /var/lib/debate-hub
  sudo install -o root -g root -m 0755 /tmp/debate-hub /opt/debate-hub/debate-hub
  sudo install -o root -g root -m 0644 /tmp/debate-hub.service /etc/systemd/system/debate-hub.service
  sudo install -o root -g root -m 0644 /tmp/debate-hub.caddy /etc/caddy/sites-enabled/debate-hub.caddy
  sudo systemctl daemon-reload
  sudo systemctl enable debate-hub
  sudo systemctl restart debate-hub
  sudo caddy validate --config /etc/caddy/Caddyfile
  sudo systemctl reload caddy
  curl --fail --silent http://127.0.0.1:8097/healthz
  echo
  systemctl is-active debate-hub caddy'
