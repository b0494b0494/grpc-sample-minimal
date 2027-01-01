# ocr-processing Specification

## Purpose

アップロードされた文書と画像を、有効な OCR エンジンごとに処理し、エンジン別の結果を保存して比較できるようにする。

## Requirements

### Requirement: 有効な全エンジンが処理する
システムは、OCR 対象のファイル1件につき、有効な各エンジンへのタスクを1件ずつ投入しなければならない (MUST)。

#### Scenario: 2エンジンが有効
- **WHEN** `OCR_ENGINES=tesseract,easyocr` で画像をアップロードする
- **THEN** `tesseract` と `easyocr` の結果が1件ずつ保存される

#### Scenario: 指定がない
- **WHEN** `OCR_ENGINES` が未設定でアップロードする
- **THEN** `tesseract` のタスクだけが投入される

### Requirement: 手動の OCR も全エンジンが処理する
システムは、手動で OCR を開始した場合も、有効な各エンジンへのタスクを投入しなければならない (MUST)。

#### Scenario: 手動で開始
- **WHEN** 2エンジンが有効な状態で OCR を開始する
- **THEN** `tesseract` と `easyocr` の両方が処理する

### Requirement: 投入の失敗は隠さない
システムは、キューへの投入に失敗した場合、エラーとして扱わなければならない (MUST)。

#### Scenario: キューに接続できない
- **WHEN** 手動で OCR を開始してキューに接続できない
- **THEN** エラーが返る

### Requirement: ワーカーの起動前のタスクは失われない
システムは、OCR サービスが起動する前に投入されたタスクを、起動後に処理しなければならない (MUST)。

#### Scenario: EasyOCR が後から起動する
- **WHEN** EasyOCR のサービスが止まっている間にアップロードし、後で起動する
- **THEN** `easyocr` の結果が保存される

### Requirement: 結果はエンジンごとに独立する
OCR サービスは、自分のエンジン名でだけ結果を保存しなければならない (MUST)。他のエンジンの結果を上書きしてはならない (MUST NOT)。

#### Scenario: 片方が失敗する
- **WHEN** EasyOCR の処理が失敗し、Tesseract が成功する
- **THEN** `easyocr` は `failed`、`tesseract` は `completed` のままになる

### Requirement: 未対応のエンジン指定は起動に失敗する
server と OCR サービスは、使えないエンジン名が指定された場合、起動を失敗させなければならない (MUST)。

#### Scenario: 知らない名前
- **WHEN** `OCR_ENGINES=unknown` で server か OCR サービスを起動する
- **THEN** エラーを出して終了する
