# grpc-auth Specification

## Purpose

gRPC サーバーと OCR サービスの呼び出しを、共有トークンで認証する。

## Requirements

### Requirement: 空のトークン設定を拒否する
サーバーは `AUTH_TOKEN` が空の場合、起動してはならない (MUST NOT)。

#### Scenario: AUTH_TOKEN が未設定
- **WHEN** `AUTH_TOKEN` を設定せずにサーバーを起動する
- **THEN** エラーを出力して終了する

#### Scenario: AUTH_TOKEN が設定済み
- **WHEN** `AUTH_TOKEN` を設定して起動し、同じ値を `authorization` に付けて呼び出す
- **THEN** 呼び出しは成功する
