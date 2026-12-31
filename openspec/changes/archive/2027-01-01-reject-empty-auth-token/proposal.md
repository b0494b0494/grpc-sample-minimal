## Why

`AUTH_TOKEN` が未設定だと期待値が空文字になり、空の `authorization` ヘッダーを送ると認証を通ってしまう。

## What Changes

- サーバーと OCR サービスは、`AUTH_TOKEN` が空なら起動に失敗する。
- やらないこと: 認証方式の変更(TLS、JWT など)、フロントエンドに埋め込まれるトークンの扱い。

## Capabilities

### New Capabilities

- `grpc-auth`: gRPC 呼び出しのトークン認証

### Modified Capabilities

## Impact

`server/main.go`、`server/ocr/main.go`。`.env` に `AUTH_TOKEN` がない環境は起動しなくなる。
