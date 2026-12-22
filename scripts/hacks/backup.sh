#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$script_dir/../../.env"

: "${SERVER_IP:?could not find SERVER_IP var in .env}"

backup_dir="$HOME/Documents/Kira/backup"
mkdir -p "$backup_dir"

filename="$backup_dir/$(date +%Y-%m-%d).dump"

ssh "root@$SERVER_IP" \
  'cd /opt/kira && docker compose exec -T postgres pg_dump -U kira -d kira -Fc' \
  > "$filename"

echo "Backup saved: $filename"