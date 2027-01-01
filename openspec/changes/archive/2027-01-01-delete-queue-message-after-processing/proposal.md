# Proposal

## Why

SQS と Azure Queue はメッセージを削除しないので、30秒ごとに再配信され、同じ OCR を繰り返す。
Pub/Sub は逆に処理の前に確認応答するので、処理中に落ちるとタスクが失われる。

## What Changes

- 3種のキューすべてで、結果を保存した後にだけメッセージを削除(確認応答)する
- 処理が長い間は、再配信されないように期限を延ばす
- SQS と Azure は、配信が3回を超えたら `failed` を保存して削除する

## やらないこと

- キュー障害時にプロセス内キューへ代える動きの見直し
- デッドレターキューの作成、並列数の変更
- Pub/Sub の配信回数の上限(デッドレター設定が必要なため)

## Capabilities

### New Capabilities
- `ocr-task-queue`: OCR タスクの配信、完了、再試行の振る舞い

### Modified Capabilities

## Impact

`server/domain` のキュー3種と `OCRTask`、`server/ocr` のワーカー。
`separate-ocr-queues-per-engine` の後に実装する。
