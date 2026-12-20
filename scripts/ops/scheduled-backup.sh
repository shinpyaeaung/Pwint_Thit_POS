#!/usr/bin/env bash
# Run under flock. Only the independent remote verifier may write offsite.
set -euo pipefail
umask 077
: "${BACKUP_STATE:?}"
mkdir -p "$BACKUP_STATE"
trap 'touch "$BACKUP_STATE/failed"; echo backup_failed >&2' ERR
start=$(date +%s)
bash "$(dirname "$0")/archive.sh" backup
printf '%s\n' "$start" > "$BACKUP_STATE/local.tmp"
mv "$BACKUP_STATE/local.tmp" "$BACKUP_STATE/local"
rm -f "$BACKUP_STATE/failed"
