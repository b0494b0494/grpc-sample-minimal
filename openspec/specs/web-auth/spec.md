# web-auth Specification

## Purpose

webapp の HTTP API を、合言葉でログインしたブラウザだけが使えるようにし、認証のないまま起動することや、別のサイトから操作されることを防ぐ。

## Requirements

### Requirement: 合言葉がなければ起動しない
webapp は `WEB_AUTH_TOKEN` が空の場合、起動してはならない (MUST NOT)。

#### Scenario: 未設定
- **WHEN** `WEB_AUTH_TOKEN` を設定せずに webapp を起動する
- **THEN** エラーを出して終了する

### Requirement: API はログインが必要
システムは、`/api/login` 以外の `/api/` へのリクエストを、有効なセッションがなければ 401 で拒否しなければならない (MUST)。拒否したリクエストは gRPC サーバーに渡してはならない (MUST NOT)。

#### Scenario: 未ログインで削除
- **WHEN** Cookie なしで `/api/delete-file` を呼ぶ
- **THEN** 401 が返り、ファイルは削除されない

#### Scenario: 画面の表示
- **WHEN** 未ログインで画面を開く
- **THEN** ログイン画面が表示される

### Requirement: ログインとログアウト
システムは、正しい合言葉に対してだけ `HttpOnly` と `SameSite=Strict` の Cookie でセッションを発行しなければならない (MUST)。ログアウトしたセッションは無効にしなければならない (MUST)。

#### Scenario: 正しい合言葉
- **WHEN** 正しい合言葉でログインする
- **THEN** 以後のファイル操作、OCR、ストリーミングが使える

#### Scenario: 誤った合言葉
- **WHEN** 誤った合言葉でログインする
- **THEN** 401 が返り、Cookie は発行されない

#### Scenario: ログアウト後
- **WHEN** ログアウトした後、同じ Cookie で API を呼ぶ
- **THEN** 401 が返る

### Requirement: 別のオリジンからの変更を拒否する
システムは、`Origin` が自分と異なる POST と DELETE を 403 で拒否しなければならない (MUST)。

#### Scenario: 別のポートのページから
- **WHEN** ログイン中のブラウザが、`http://localhost:9999` のページから削除を送る
- **THEN** 403 が返り、ファイルは削除されない
