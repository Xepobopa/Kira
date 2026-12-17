#!/usr/bin/env sh
set -eu

MODE=${1:-prod}
case "$MODE" in
  prod) OVERRIDE="compose.prod.yaml" ;;
  dev) OVERRIDE="compose.dev.yaml" ;;
  *)
    echo "Usage: $0 [prod|dev]" >&2
    exit 1
    ;;
esac

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_DIR=$(dirname -- "$SCRIPT_DIR")
cd "$REPO_DIR"

echo "==> Fetching and pulling latest changes..."
git fetch --prune
git pull --ff-only

echo "==> Recreating containers ($MODE) without removing volumes..."
docker compose -f compose.yaml -f "$OVERRIDE" down
docker compose -f compose.yaml -f "$OVERRIDE" up -d --build

echo "==> Current container status:"
docker compose -f compose.yaml -f "$OVERRIDE" ps
