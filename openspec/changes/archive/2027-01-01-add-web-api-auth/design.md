# Design

## Context

画面は React の SPA で、Go の webapp が静的ファイルと `/api/` を同じポートで配る。
API の呼び方は `fetch`、`EventSource`、`img` などの URL 指定、Web Worker からの `fetch` の4通りある。

## Goals / Non-Goals

**Goals:** 合言葉を知らない相手と、別のサイトのページから、API を使えないようにする。
**Non-Goals:** 盗聴への対策(TLS)、利用者の区別。

## Decisions

- **Cookie のセッションにする。** `EventSource` と `img` はヘッダーを付けられないので、`Authorization` ヘッダー方式は使えない。URL にトークンを付ける方式は、ログや履歴に残る
- **Basic 認証にしない。** 実装は小さいが、ログアウトできず、ブラウザが別サイトからのリクエストにも認証情報を付けることがある
- **`AUTH_TOKEN` と分ける。** 画面の利用者に、gRPC を直接呼べる値を渡さないため
- **セッションは webapp のメモリに持つ。** 乱数の ID を Cookie に入れる。合言葉そのものは入れない。再起動するとログインし直しになる
- **Origin を確認する。** `localhost` はポートが違っても同一サイトとして扱われるので、`SameSite` だけでは足りない
- **合言葉の比較は `crypto/subtle` で行う。**
- **Web Worker には `location.origin` を渡す。** Blob から作った Worker は相対 URL を解決できない

## Risks / Trade-offs

- HTTP なので `Secure` 属性は付けられない。公開する場合は TLS を前に置く必要がある → README に書く
- 回数制限がないので、短い合言葉は推測される → README で長いランダムな値を案内する
- Vite の開発サーバー(3000)は `Origin` と `Host` がずれる → プロキシで `Host` を書き換えない
- Cookie はポートを区別しないので、`localhost` の別のサーバーにも送られる。手元で試すサンプルとして受け入れる
