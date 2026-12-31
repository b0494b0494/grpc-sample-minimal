package domain

import (
	"context"
	"time"
)

// visibilityTimeout は受け取ったメッセージが他に再配信されない時間。
const visibilityTimeout = 30 * time.Second

// TaskCompletion はキューごとの、受け取ったメッセージの扱い。
type TaskCompletion interface {
	Done(ctx context.Context) error    // 削除(確認応答)する
	Release(ctx context.Context) error // 後で再配信されるように残す
	Extend(ctx context.Context) error  // 処理中の期限を延ばす
}

// OCRTask は OCR のタスク。
type OCRTask struct {
	Filename        string
	StorageProvider string
	EnqueuedAt      time.Time

	Attempts   int            `json:"-"` // 配信回数。0 は不明
	Completion TaskCompletion `json:"-"` // nil なら何もしない
}

func newOCRTask(filename, storageProvider string) *OCRTask {
	return &OCRTask{Filename: filename, StorageProvider: storageProvider, EnqueuedAt: time.Now()}
}

// Done はメッセージを完了にする。
func (t *OCRTask) Done(ctx context.Context) error {
	if t.Completion == nil {
		return nil
	}
	return t.Completion.Done(ctx)
}

// Release はメッセージを残す。
func (t *OCRTask) Release(ctx context.Context) error {
	if t.Completion == nil {
		return nil
	}
	return t.Completion.Release(ctx)
}

// Extend は処理中の期限を延ばす。
func (t *OCRTask) Extend(ctx context.Context) error {
	if t.Completion == nil {
		return nil
	}
	return t.Completion.Extend(ctx)
}
