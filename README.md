# dotopia（ドトピア）

要求定義 v0.2 第12章の検証1。PC のブラウザで日本語の接続確認画面を開き、Nginx 経由で Go に接続する。公開運用には使わない。

## ローカル起動

Docker Compose v2、mkcert、空いている TCP 443 が必要。Linux で Firefox や Chrome を使う場合は先に NSS ツール（Debian 系では libnss3-tools）を入れる。以下はリポジトリ直下で実行する。

1. 端末の hosts（Linux・macOS は /etc/hosts、Windows は C:\Windows\System32\drivers\etc\hosts）に管理者権限で次の行を追加する。競合する定義がないことを確認する。設定中は同名の公開サイトへのアクセスも切り替わるため、検証終了後は追加行を削除する。

   ```text
   127.0.0.1 dotopia.jp
   ```

2. ブラウザを使う端末で開発用 CA を信頼し、証明書を作る。CA の秘密鍵は共有しない。infra/certs は Git 管理外で、Nginx に読み取り専用で渡す。

   ```sh
   mkcert -install
   mkdir -p infra/certs
   mkcert -cert-file infra/certs/local.pem -key-file infra/certs/local-key.pem dotopia.jp
   docker compose up --build -d
   docker compose ps
   sh infra/smoke.sh
   ```

3. ブラウザを再起動して https://dotopia.jp を開く。「Go API に接続できました」を確認する。証明書警告が出たら進まず、hosts と CA を再確認する。
4. `docker compose stop api` 後に「もう一度確認する」で失敗表示を確認する。`docker compose start api` 後に再確認して復旧すること。ログは `docker compose logs`、終了は `docker compose down`。

## テスト

ビルド時に両サービスのテストを実行する。個別実行には Go 1.26 と Node.js 24 を使用する。

```sh
(cd api && go test ./...)
(cd web && npm ci && npm test && npm run build)
```

smoke.sh は curl でループバックに固定し、証明書、日本語画面の HTML と配信 JS、GET /api/health の応答を確認する。hosts やブラウザの信頼設定は別途確認する。API はプロセスの応答のみを示す。

## 合意事項と検証時の選択

- 合意済みの構成に沿い、web に React・TypeScript・Vite と i18next、api に Go、infra に Nginx の設定を置いた。DB、認証、同期、通話は未実装。Google の外部設定は今回不要。メール認証もまだ利用できない。
- 仮に Go 1.26、Node.js 24、Nginx 1.30、React 19、Vite 8、TypeScript 6 を使用。個々の依存は web/package-lock.json を参照。移動検証までは静的配信を推奨する。Vite 開発サーバーを常駐させる案は編集時の即時反映に有利だが、今回は HTTPS の経路を簡潔に検証できる構成を優先した。変更時は再ビルドする。
- テストは追加依存のない Go testing と node:test を仮採用。DOM の操作が増える段階でブラウザテストの導入を検討する。
- 次は Tiled と Phaser で小規模マップ、移動、衝突を確認する。MVP、座標の永続化、会話の参加条件は未決。

## 初回検証結果

クラウド上で Compose 設定検査、Go の GET・POST テスト、Web の正常・異常応答テスト2件、型検査、Vite ビルド、Compose 起動、smoke.sh が成功。Chromium でも成功表示 → API 停止時の失敗表示 → 再起動後の再確認成功を確認した。

この環境では npm ci のためにホストの CA バンドルを BuildKit secret の ca として一時的に指定した。ブラウザには検証専用の信頼ストアと名前解決を使用した。利用端末の hosts、OS の信頼設定、他のブラウザは未検証。
