#!/bin/sh
set -eu
docker compose exec -T mysql sh -ec '
  export MYSQL_PWD="$MYSQL_PASSWORD"
  mysql -h 127.0.0.1 -u dotopia dotopia -e "
    CREATE TEMPORARY TABLE smoke (display_name VARCHAR(40)) CHARACTER SET utf8mb4;
    INSERT INTO smoke VALUES (\"ドトピア\");
    SELECT display_name FROM smoke;" --default-character-set=utf8mb4 -N | grep -qx ドトピア
'
echo 'MySQL の接続と日本語の読み書きを確認しました'
