# grpc-sample-minimal

gRPC のサンプルアプリ。Go と React (Vite)。

## 地図
- `proto/greeter.proto` — API の定義。生成コードは `proto/*.pb.go`(直接編集しない。`make proto`)
- `server/` — gRPC サーバー(`application/` が呼び出しの調整、`domain/` がストレージ・キュー・OCR)
- `server/ocr/` — OCR サービス(エンジンごとに1コンテナ)
- `webapp/` — HTTP API (`handlers/`) と React (`src/`)
- `doc/` — 過去の作業メモ。現状と違うことがあるので、コードを正とする

## 進め方
- 振る舞いを変える作業は、先に OpenSpec で提案する(`/openspec-propose`)。提案に合意してから `/openspec-apply-change`、終わったら `/openspec-archive-change`。
- 依存の更新、誤字、振る舞いを変えない小さな修正は、提案なしでよい。
- バグ修正は、失敗するテストを先に書く。
- 区切りで `make verify-fast`、完了前に `make verify`。結果を出力で示す。
- コミットと push は、頼まれたときだけ行う。

## サブエージェント
- `code-reviewer` — 差分のレビュー(読み取り専用)
- `security-auditor` — 認証、入力、秘密情報、依存の確認(読み取り専用)
- `test-writer` — テストの追加

## フィードバックを残す
同じ指摘が2回出たら、次の順で仕組みにする:テスト → `make verify` やフック → このファイル。

## 注意
- Dockerfile で `go get` や `go mod tidy` をしない(`go.mod` の固定が崩れる)。
- `.env` は読まない。
