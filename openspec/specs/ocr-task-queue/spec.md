# ocr-task-queue Specification

## Purpose

OCR タスクが失われず、完了後に繰り返されないように、SQS、Azure Queue、Pub/Sub の各キューで、メッセージの完了、処理中の期限の延長、処理時間と再試行の上限を定める。

## Requirements

### Requirement: 結果を保存してから完了にする
システムは、OCR の結果(`completed` または `failed`)の保存に成功した後にだけ、メッセージを削除しなければならない (MUST)。

#### Scenario: 成功
- **WHEN** 結果の保存に成功する
- **THEN** そのタスクは再配信されない

#### Scenario: 保存に失敗または途中で停止
- **WHEN** 結果を保存できない、ストレージから一時的に取得できない、またはプロセスが処理中に止まる
- **THEN** メッセージは残り、後で再配信される

#### Scenario: 壊れたメッセージ
- **WHEN** 本文が空か解析できない
- **THEN** 削除する

### Requirement: 処理中は再配信しない
システムは、処理が配信の期限より長い場合、処理中の期限を延ばさなければならない (MUST)。

#### Scenario: 長い処理
- **WHEN** OCR に90秒かかる
- **THEN** 同じタスクが他のワーカーに渡らない

### Requirement: 処理時間には上限がある
システムは、1件の処理が10分を超えた場合、打ち切って `failed` を保存しなければならない (MUST)。

#### Scenario: 処理が固まる
- **WHEN** OCR が10分以内に終わらない
- **THEN** `failed` を保存して完了にする

### Requirement: 再試行には上限がある
SQS と Azure Queue では、3回を超えて配信されたタスクは OCR を実行せず、結果を保存して削除しなければならない (MUST)。結果を保存できない場合は残す。

#### Scenario: 何度も失敗
- **WHEN** 同じタスクが4回目の配信になる
- **THEN** OCR を実行せず `failed` を保存して削除する

#### Scenario: すでに成功している
- **WHEN** 4回目の配信で、投入後に保存された `completed` がある
- **THEN** 結果を上書きせずに削除する
