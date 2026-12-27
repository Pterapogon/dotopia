# dotopia（ドトピア）

要求定義 v0.2 第12章の検証1〜2。PC のブラウザで日本語の接続確認画面を開き、Nginx 経由で Go に接続する。公開運用には使わない。

## ローカル起動

Docker Compose v2.17 以上、mkcert、空いている TCP 443 が必要。Linux で Firefox や Chrome を使う場合は先に NSS ツール（Debian 系では libnss3-tools）を入れる。以下はリポジトリ直下で実行する。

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
- MVP、座標の永続化、会話の参加条件は未決。

## 初回検証結果

クラウド上で Compose 設定検査、Go の GET・POST テスト、Web の正常・異常応答テスト2件、型検査、Vite ビルド、Compose 起動、smoke.sh が成功。Chromium でも成功表示 → API 停止時の失敗表示 → 再起動後の再確認成功を確認した。

この環境では npm ci のためにホストの CA バンドルを BuildKit secret の ca として一時的に指定した。ブラウザには検証専用の信頼ストアと名前解決を使用した。利用端末の hosts、OS の信頼設定、他のブラウザは未検証。

## 星降るアトリエ

起動後、接続表示の下に星空と室内マップが表示される。右上の接続表示をクリックして API を再確認できる。

Tiled 1.8.2 で書き出した `web/public/office/office.tmj` は直接編集できる。独自制作の office.png を同じディレクトリに置き、タイルセットは埋め込み、タイルデータは非圧縮の配列で保存する。床と壁は Floor、家具は Furniture に配置する。16 px 四方のタイルを横22、縦12に固定した検証用マップで、正式なフロア寸法は未決。

描画には Tiled JSON の読み込み実績がある Phaser 3.90 を仮採用。Phaser 4 への移行は描画や入力の互換性を確認してから判断する。Web のテストで画像寸法、マップ寸法、両レイヤーのタイル参照を検査する。

## アバターの移動

黄色の印が付いたスライムを矢印キーで動かす。短押しで1マス、長押しで連続移動。位置は接続中だけ共有され、再読み込みで新たに入室する。

検証では自由移動と比較して衝突を再現しやすい4方向のマス移動を採用した。1マス140ミリ秒、上3行と左右・下各1列分の外周、および Furniture の全タイルを進入不可とする。これらは検証値で、サーバーの権限判定には使わない。

Web テストで四方向、外周、机とソファを確認する。ブラウザでは開始位置から上を長押しするとソファの手前、そこから左で机の横、下で壁の手前に止まることを確認する。

今回の検証では Compose 上の Web テスト6件、型検査、ビルドと HTTPS スモークテストが成功。Chromium で右への短押し、上・左・下への長押しによるソファ・机・壁の手前での停止、停止後の再移動を確認した。

## ローカルの参加者一覧

Nginx 経由の `wss://dotopia.jp/api/office` はブラウザの接続ごとに一時 ID を発行する。入退室時に本人の ID（self）と全員の一覧（players）を配信する。画面を閉じるか接続が切れると退出する。Go のテストは実際に WebSocket を2本接続し、参加・退出と不正な Origin の拒否を検証する。

この検証は単一プロセス・単一ルーム専用。Origin 検査だけでは利用者を認証できないため、ローカル環境限定で使う。複数インスタンスでの運用には Valkey などを使った共有が必要になる。

### 位置の同期

API は起動時に Compose のビルド時に読み取り専用でコピーする /office.tmj を読み込む。マップを変更したらフロントと API の再ビルドを行う。各ブラウザは方向（例 `{"direction":"ArrowUp"}`）だけを送信し、Go 側が接続元の位置、外周、家具を確認して players の各要素に id、x、y を返す。連続操作は検証用に100ミリ秒未満の間隔を無視する。

参加時は中央付近の空きマスを優先する。重なりは許容し、人数制限は設けない。位置は切断とともに破棄する。WebSocket 経由で他人の ID や任意座標を送っても反映されないこと、移動間隔、壁と家具は Go テストで確認する。

### ブラウザ間で移動を確認する

1. https://dotopia.jp を2つのウィンドウで開く。在室人数が両方とも2人になり、黄色い印が自分、番号が相手に付くことを確認する。
2. 一方で左、他方で右の矢印を押し、それぞれの移動が両画面に反映されることを確認する。
3. 一方を閉じ、残る画面から相手が消え、人数が1人に戻ることを確認する。
4. `docker compose stop api` で「再接続中…」に変わり、`docker compose start api` で自動的に再入室することを確認する。右上の Go API 表示は手動で再確認した時点の状態を示す。

同じマスに複数人がいる場合は重なって描画される。在室人数には全員が含まれる。接続時の一時 ID はアカウント ID ではない。

## 音声検証用のオプション

通常の Compose に LiveKit を加える場合、OpenSSL がある端末で `sh infra/voice.sh up -d --build`、終了は `sh infra/voice.sh down`。LiveKit 1.9.9 のシグナリングは Nginx の /rtc 経由。メディア用にループバックの TCP 7881 と UDP 7882 を使用する。別端末や公開運用には対応しない。

起動ごとにランダムな鍵を作り、API と LiveKit の両方に環境変数で渡す。再起動時は必ず両方を一緒に起動する。Docker の管理権限で環境変数を参照できるため、inspect の出力や接続 URL を共有しない。認証情報をファイルに保存したり Git に追加したりする必要はない。
