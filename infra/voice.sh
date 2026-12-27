#!/bin/sh
set -eu
# Generate a fresh pair in memory. Both containers must be started together.
case "${1:-}" in
  up|down) ;;
  *) echo 'usage: sh infra/voice.sh up|down' >&2; exit 2 ;;
esac
DOTOPIA_LK_KEY=$(openssl rand -hex 12)
DOTOPIA_LK_SECRET=$(openssl rand -hex 32)
export DOTOPIA_LK_KEY DOTOPIA_LK_SECRET
exec docker compose -f compose.yaml -f compose.voice.yaml "$@"
