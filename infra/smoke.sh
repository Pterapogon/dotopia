#!/bin/sh
set -eu
ca="${CAROOT:-$(mkcert -CAROOT)}/rootCA.pem"
local_get() {
  curl --fail --silent --show-error --max-time 10 --noproxy '*' \
    --resolve dotopia.jp:443:127.0.0.1 --cacert "$ca" "https://dotopia.jp$1"
}
html=$(local_get /)
echo "$html" | grep -q 'lang="ja"'
js=$(echo "$html" | sed -n 's/.*src="\(\/assets\/index-[^"]*\.js\)".*/\1/p')
test -n "$js"
local_get "$js" | grep 'Go API に接続できました' >/dev/null
local_get /office/office.tmj >/dev/null
local_get /office/office.png >/dev/null
test "$(local_get /api/health)" = '{"status":"ok"}'
echo 'HTTPS・日本語リソース・Go API の確認に成功しました'
