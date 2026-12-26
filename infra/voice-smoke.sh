#!/bin/sh
set -eu
ca="${CAROOT:-$(mkcert -CAROOT)}/rootCA.pem"
sh infra/smoke.sh
# Requests without a token must reach LiveKit and be denied.
code=$(curl -sS --max-time 10 --noproxy '*' --resolve dotopia.jp:443:127.0.0.1 \
  --cacert "$ca" -o /dev/null -w '%{http_code}' https://dotopia.jp/rtc/validate)
test "$code" = 401
# TURN uses the same certificate and no HTTP ALPN.
openssl s_client -connect 127.0.0.1:443 -servername dotopia.jp \
  -verify_hostname dotopia.jp -CAfile "$ca" -verify_return_error -brief </dev/null
echo 'シグナリングの認証拒否と中継用 TLS の確認に成功しました'
