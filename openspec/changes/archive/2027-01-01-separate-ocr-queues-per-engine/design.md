# Design

## Context

- キューは保存先ごとに1本(SQS `ocr-tasks-queue`、Azure `ocr-tasks-queue`、Pub/Sub トピック `ocr-tasks`)
- `server/ocr/main.go` は `OCR_ENGINES` を読むが、登録は Tesseract 固定
- `NewEasyOCREngine` はあるが、どこからも登録されていない

## Goals / Non-Goals

**Goals:** エンジン別のキューと結果。既定(Tesseract のみ)の動きは変えない。
**Non-Goals:** 配信の保証(次の変更で扱う)。

## Decisions

- **キュー名にエンジン名を付ける**(`ocr-tasks-<engine>`。Pub/Sub はトピックとサブスクリプションをエンジンごと)。
  代案: Pub/Sub の1トピック複数購読は GCP だけで使え、3種で仕組みがそろわないので採らない。
- **server が `OCR_ENGINES` を見て、エンジンの数だけ投入する**。compose では値を別々に書く(server は両方、各 OCR サービスは自分の1つ)。同じ値を渡すと、Python のないイメージも EasyOCR を登録してしまう。名前は重複を除いて検証する。
  代案: OCR 側で配り直すと、配る役の状態が増える。
- **キューのキャッシュは(保存先, エンジン)をキーにする**。今は `NewQueueService` と `QueueManager` が保存先だけをキーにし、Azure はクライアントを全体で1つだけ持つ。名前を変えるだけでは分かれないので、`QueueManagerInterface` も変え、Azure の全体キャッシュをやめる。
- **手動の OCR もキューに投入する**。今は map の順で選ばれた1台だけを呼ぶ。
  代案: server が全台を呼ぶと、経路が2つのままになる。
- **投入側が Pub/Sub のサブスクリプションも作る**(`AlreadyExists` は成功扱い)。今はワーカーが作るので、起動前のメッセージが消える。
- **投入の失敗はエラーを返す**。今のプロセス内キューは、別プロセスのワーカーが読めない。
- **server と OCR サービスの対応エンジン名は1か所で定義する**(`server/domain`)。
- **EasyOCR の出力は標準出力だけを読む**。今は標準エラーを混ぜて読むので、警告が出ると JSON を解析できない。
- 呼び出しの打ち切りを EasyOCR のプロセスに引き継ぐ(上限の時間は残す)。
- EasyOCR は `verbose=False` で呼び、モデルはイメージのビルド時に取得する。初回の取得が60秒の制限と出力の解析を壊さないようにする。

## Risks / Trade-offs

- [EasyOCR のイメージが未確認] → タスクの最初にビルドする。失敗したら compose から外す案に戻して相談する。
- [モデルをイメージに入れるのでさらに大きくなる] → ビルドして大きさを確かめる。
- [この変更だけでは再配信が残り、遅い EasyOCR が繰り返し動く] → 次の変更と続けて入れる。
- [server と OCR サービスの `OCR_ENGINES` がずれる] → 読まれないキューができる。compose で同じ値を使い、起動ログに出す。
- [SQLite を3コンテナが書く] → 既存の構成。ロックのエラーは次の変更の再試行で扱う。

## Migration Plan

エミュレータは開発用なので、古いキューのタスクは移さない。`docker compose up --build` で全イメージを作り直す。
以前に誤って保存された `failed` は、手動の OCR で再実行する。戻すときは、この変更を取り消す。
