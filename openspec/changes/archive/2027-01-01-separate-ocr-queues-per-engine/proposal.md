# Proposal

## Why

Tesseract と EasyOCR の2つのコンテナが同じキューを取り合うが、どちらも Tesseract しか登録していない。
EasyOCR 側は結果が0件になり、`tesseract` の名前で `failed` を保存して、成功した結果を上書きする。2エンジンの比較もできない。

## What Changes

- OCR のキューをエンジンごとに分け、有効な全エンジンが対象の全ファイルを処理する
- OCR サービスは `OCR_ENGINES` で指定されたエンジンを登録し、そのキューだけを読む
- 結果と失敗は、実際のエンジン名で保存する
- 手動の OCR も、アップロードと同じく各エンジンのキューに投入する(server から OCR サービスを直接呼ぶのをやめる)
- キューへの投入に失敗したら、プロセス内キューで代用せずにエラーを返す
- compose の `server` に `OCR_ENGINES=tesseract,easyocr`、各 OCR サービスに自分のエンジン名を設定する
- **BREAKING** キューの名前が変わる。古いキューに残ったタスクは処理されない

## やらないこと

- メッセージの削除と再試行(別の変更 `delete-queue-message-after-processing`)
- OCR の精度の調整、エンジンの追加
- SQLite の置き換え、`.proto` の変更

## Capabilities

### New Capabilities
- `ocr-processing`: アップロードされた文書を、有効な OCR エンジンごとに処理して結果を保存する振る舞い

### Modified Capabilities

## Impact

`server/application`(投入)、`server/domain`(キュー3種)、`server/ocr`(登録とワーカー)、`docker-compose.yml`、README。
EasyOCR の実行イメージ(PyTorch を含み数GB)は、まだビルドして確かめていない。
