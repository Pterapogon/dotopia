# dotopia のローカル環境構築

[README に戻る](../README.md)

PC 1台で、登録から移動・近接通話まで試す手順です。Linux・macOS のシェルを想定しています。Windows で WSL を使う場合も、hosts と証明書の信頼設定はブラウザを動かす Windows 側で行います。

## 1. 必要なものをそろえる

- Git、Docker Engine と Docker Compose（Docker Desktop でも可）
- [mkcert](https://github.com/FiloSottile/mkcert#installation)、OpenSSL、curl、sh
- Linux で Chrome や Firefox を使う場合は mkcert の実行前に NSS ツール（Debian 系では `libnss3-tools`）をインストール

| 構成 | Compose | 空けておくポート |
| --- | --- | --- |
| 音声あり | 2.24.4 以上 | TCP 443・5349・7881、UDP 3478・7882 |
| 音声なし | 2.17 以上 | TCP 443 |

Docker を起動し、次のコマンドで確認します。Go と Node.js はコンテナ内で使うため、起動だけならPCへのインストールは不要です。

```sh
docker info >/dev/null
docker compose version
mkcert -version
```

## 2. リポジトリを取得する

```sh
git clone https://github.com/Pterapogon/dotopia.git
cd dotopia
```

PR の内容を試す場合は、対象のブランチに切り替えてください。以降のコマンドはこのディレクトリで実行します。

## 3. dotopia.jp を自分のPCに向ける

管理者権限で hosts を開き、同じ名前の定義と重複しないよう次の1行を追加します。

- Linux・macOS は `/etc/hosts`
- Windows は `C:\Windows\System32\drivers\etc\hosts`

```text
127.0.0.1 dotopia.jp
```

設定中はこのPCから同名の公開サイトに接続できません。開発を終えたら追加した行を削除してください。

## 4. HTTPS とデータベースを準備する

ブラウザを使うPCで開発用の認証局を信頼し、dotopia.jp 用の証明書を発行します。

```sh
mkcert -install
mkdir -p infra/certs
mkcert -cert-file infra/certs/local.pem -key-file infra/certs/local-key.pem dotopia.jp
sh infra/init-db.sh
```

ブラウザを再起動します。WSL の場合は Windows 側の mkcert で発行した2ファイルを上記の場所に配置します。

**秘密鍵とDBの設定ファイルは共有しないでください。** 初期化スクリプトは `.env.mysql` と `.env.root` を自動生成します。既存のDBを使い続ける場合はこの2ファイルを保管してください。再生成してもDB側のパスワードは変わりません。

## 5. 起動する

どちらか一方を選びます。初回はイメージの取得とビルドに時間がかかります。

### 音声あり

```sh
sh infra/voice.sh up -d --build
sh infra/voice-smoke.sh
```

起動ごとに通話用の鍵が生成されます。API と LiveKit は必ずこのスクリプトで一緒に起動してください。

### 音声なし

```sh
docker compose up -d --build
sh infra/smoke.sh
```

### どちらの構成でも

```sh
docker compose ps
sh infra/db-smoke.sh
```

MySQL が healthy になり、HTTPS・Go API と MySQL の確認に成功すれば準備完了です。起動直後に失敗した場合は、数秒待って確認用のスクリプトだけを再実行してください。

## 6. ブラウザで入室する

1. [https://dotopia.jp](https://dotopia.jp) で「Go API に接続できました」と表示されることを確認します。証明書の警告が出た場合は先へ進まず、手順3・4を確認してください。
2. 「アカウントを作成」でテスト用のメールアドレス（例 `alice@example.invalid`）とパスワード（12文字以上、UTF-8で72バイト以内）を入力し、「登録して入室」を押します。
3. 共有ロビーで矢印キーを押し、黄色い印のスライムが動けば成功です。[2人で話してみる](../README.md) も試せます。

## 7. 停止・再起動する

| 構成 | 停止 | 次回起動 |
| --- | --- | --- |
| 音声あり | `sh infra/voice.sh down` | `sh infra/voice.sh up -d` |
| 音声なし | `docker compose down` | `docker compose up -d` |

通常の停止では登録データが残ります。構成を切り替えるときは現在の構成を停止し、手順5に戻ります。ソースを更新した場合も手順5で再ビルドしてください。

## うまく動かないとき

| 症状 | 確認すること |
| --- | --- |
| 443 番ポートを使用中 | 別のWebサーバーや開発環境が使っていないか確認します。 |
| 検証スクリプトは成功するがブラウザで開けない | スクリプトは接続先と認証局を直接指定します。ブラウザ側の hosts、認証局の信頼設定、プロキシを確認します。 |
| API に接続できない | `docker compose ps` と `docker compose logs --tail=50 api mysql nginx` で起動状態を確認します。ログや環境変数はそのまま共有しないでください。 |
| 通話できない | 音声ありで起動し、両画面で通話を有効にします。マイクの許可とミュートを確認し、「音声を再生」が出たら押します。ハウリング防止にはヘッドホンを使います。 |

## Google ログイン（任意）

メール登録には外部設定は不要。Google を使う場合だけ、Google Cloud でウェブアプリ用 OAuth クライアントを作成し、リダイレクト URI に `https://dotopia.jp/api/auth/google/callback` を完全一致で登録する。Google 側の同意画面・テストユーザー・ドメインの利用条件は導入者の設定による。hosts に追加しただけではドメインの所有権は証明できない。

起動するシェルに DOTOPIA_GOOGLE_CLIENT_ID と DOTOPIA_GOOGLE_CLIENT_SECRET を安全に設定し、API を再作成する。認証情報をブラウザ向けの環境変数やコミットに含めない。片方でも未設定なら Google のログイン経路は無効になる。設定状況は GET /api/auth/providers の google で確認できる。

認可コードと PKCE を使用する。Google UserInfo が確認済みと返したアドレスのみ受け付け、利用者の識別は Google の sub に固定する。メール登録と同じアドレスでも自動統合しない。連携には両方の本人確認を行う仕組みが必要で、現時点では既存の方法でログインする。

Google の両方の環境変数を設定すると、ログイン画面に「Google でログイン」が表示される。認可が中断された場合はログイン画面に戻り、メールでも再試行できる。Google の実アカウントを使わずにテストする場合は、Go の模擬プロバイダーと tests のブラウザテストを使用する。実際の Google での同意とリダイレクトは未検証。
