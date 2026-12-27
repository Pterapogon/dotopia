#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
umask 077
set -C
generate() {
  if [ -f "$1" ]; then
    grep -Eq "^$2=[0-9a-f]{64}$" "$1" || { echo "$1 の設定を確認してください" >&2; exit 1; }
    return
  fi
  value=$(openssl rand -hex 32)
  printf '%s=%s\n' "$2" "$value" > "$1"
}
generate .env.mysql MYSQL_PASSWORD
generate .env.root MYSQL_ROOT_PASSWORD
