# Tasks

## 1. webapp の認証

- [x] 1.1 空の `WEB_AUTH_TOKEN` で起動に失敗する。検証: `go test ./webapp/`
- [x] 1.2 ログイン、ログアウト、セッション確認の API を追加する。検証: `go test ./webapp/...`
- [x] 1.3 `/api/` を認証で保護し、別オリジンの POST と DELETE を拒否する。全ルートを表にしたテストを先に書く。検証: `go test ./webapp/...`

## 2. 画面

- [x] 2.1 API の URL を同じオリジンにする(Worker には `location.origin` を渡す)。検証: `npm test`
- [x] 2.2 ログイン画面とログアウトを追加し、401 でログイン画面に戻す。検証: `npm test` と `npm run typecheck`

## 3. 設定と確認

- [x] 3.1 compose に `WEB_AUTH_TOKEN` を追加し、README を更新する。検証: `docker compose config`
- [x] 3.2 ブラウザで、ログイン、アップロード、プレビュー、チャット、ログアウトを確認する
- [x] 3.3 `make verify` が成功する
