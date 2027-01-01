# Proposal

## Why

webapp の HTTP API には認証がない。ポート 8080 に届く相手は、誰でもファイルの一覧、ダウンロード、削除と OCR を実行できる。
webapp が自分の `AUTH_TOKEN` を付けて gRPC サーバーを呼ぶので、サーバー側の認証も素通りになる。
今は `127.0.0.1` だけに公開しているが、利用者のブラウザで開いた別のサイトからのリクエストは防げない。

## What Changes

- `/api/` 以下は、ログインしたブラウザだけが使える。未ログインは 401
- 合言葉は環境変数 `WEB_AUTH_TOKEN`。画面で入力すると、セッションの Cookie(`HttpOnly`、`SameSite=Strict`)を受け取る
- 別のオリジンからの、状態を変えるリクエスト(POST、DELETE)は拒否する
- 画面にログインとログアウトを追加する
- 画面は、開いているのと同じオリジンの API を呼ぶ(`http://localhost:8080` の固定をやめる)
- **BREAKING** `WEB_AUTH_TOKEN` が空だと webapp は起動しない
- **BREAKING** `curl` などで API を直接呼ぶ場合も、先にログインが必要になる

## やらないこと

- TLS。LAN や外部への公開はこの変更だけでは安全にならないので、compose のポートは `127.0.0.1` のままにする
- 利用者ごとのアカウント、権限、ログイン失敗の回数制限
- gRPC と OCR サービスの認証の変更(ポート 50051 から 50053 の公開範囲も含む)

## Capabilities

### New Capabilities
- `web-auth`: webapp の HTTP API を、ログインしたブラウザだけが使えるようにする

### Modified Capabilities

## Impact

`webapp/`(Go の認証、React の画面と API 呼び出し)、`docker-compose.yml`、README。`.env` に `WEB_AUTH_TOKEN` の追加が必要。
