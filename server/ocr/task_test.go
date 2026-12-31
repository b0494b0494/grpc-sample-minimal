package main

import (
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"grpc-sample-minimal/server/domain"
)

type fakeCompletion struct{ done, released, extended atomic.Int32 }

func (c *fakeCompletion) Done(context.Context) error    { c.done.Add(1); return nil }
func (c *fakeCompletion) Release(context.Context) error { c.released.Add(1); return nil }
func (c *fakeCompletion) Extend(context.Context) error  { c.extended.Add(1); return nil }

type funcOCR struct {
	domain.OCRService
	run func() *domain.OCRResult
}

func (o funcOCR) ProcessDocument(context.Context, string, io.Reader, []string) (map[string]*domain.OCRResult, error) {
	return map[string]*domain.OCRResult{"tesseract": o.run()}, nil
}

func succeed() *domain.OCRResult { return &domain.OCRResult{EngineName: "tesseract"} }

type taskRepo struct {
	recordingRepo
	saveErr  error
	existing *domain.OCRResult
}

func (r *taskRepo) SaveOCRResult(ctx context.Context, result *domain.OCRResult) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	return r.recordingRepo.SaveOCRResult(ctx, result)
}

func (r *taskRepo) GetOCRResult(context.Context, string, string, string) (*domain.OCRResult, error) {
	return r.existing, nil
}

func run(repo domain.OCRResultRepository, storage domain.StorageService, ocr func() *domain.OCRResult, attempts int, timeout time.Duration) *fakeCompletion {
	completion := &fakeCompletion{}
	taskRunner{
		engine:        "tesseract",
		ocrService:    funcOCR{run: ocr},
		ocrResultRepo: repo,
		getStorageService: func(context.Context, string) (domain.StorageService, error) {
			return storage, nil
		},
		extendEvery:   5 * time.Millisecond,
		timeout:       timeout,
		maxDeliveries: 3,
	}.handle(context.Background(), &domain.OCRTask{
		Filename: "a.png", StorageProvider: "s3", EnqueuedAt: time.Now(), Attempts: attempts, Completion: completion,
	})
	return completion
}

type unreachableStorage struct{ domain.StorageService }

func (unreachableStorage) DownloadFile(context.Context, string) (io.Reader, error) {
	return nil, errors.New("connection refused")
}

func TestTaskIsCompletedOnlyWhenSaved(t *testing.T) {
	c := run(&taskRepo{}, oneFileStorage{}, succeed, 1, time.Minute)
	if c.done.Load() != 1 || c.released.Load() != 0 {
		t.Errorf("success: done=%d released=%d", c.done.Load(), c.released.Load())
	}

	c = run(&taskRepo{saveErr: errors.New("disk full")}, oneFileStorage{}, succeed, 1, time.Minute)
	if c.done.Load() != 0 || c.released.Load() != 1 {
		t.Errorf("save failure: done=%d released=%d", c.done.Load(), c.released.Load())
	}

	repo := &taskRepo{}
	c = run(repo, unreachableStorage{}, succeed, 1, time.Minute)
	if c.done.Load() != 0 || c.released.Load() != 1 || len(repo.saved) != 0 {
		t.Errorf("storage outage: done=%d released=%d saved=%v", c.done.Load(), c.released.Load(), repo.saved)
	}
}

func TestLongTaskIsExtendedAndStops(t *testing.T) {
	c := run(&taskRepo{}, oneFileStorage{}, func() *domain.OCRResult {
		time.Sleep(50 * time.Millisecond)
		return succeed()
	}, 1, time.Minute)
	extended := c.extended.Load()
	time.Sleep(30 * time.Millisecond)
	if extended == 0 || c.extended.Load() != extended || c.done.Load() != 1 {
		t.Errorf("extended=%d later=%d done=%d", extended, c.extended.Load(), c.done.Load())
	}
}

func TestStuckTaskFailsAfterTimeout(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	repo := &taskRepo{}
	c := run(repo, oneFileStorage{}, func() *domain.OCRResult {
		<-release
		// 打ち切った後に戻っても、テストの記録には触れない
		select {}
	}, 1, 30*time.Millisecond)
	if c.done.Load() != 1 || len(repo.saved) != 1 || repo.saved[0] != "failed" {
		t.Errorf("done=%d saved=%v", c.done.Load(), repo.saved)
	}
}

func TestPanicIsSavedAndCompleted(t *testing.T) {
	repo := &taskRepo{}
	c := run(repo, oneFileStorage{}, func() *domain.OCRResult { panic("boom") }, 1, time.Minute)
	if c.done.Load() != 1 || len(repo.saved) != 1 || repo.saved[0] != "failed" {
		t.Errorf("done=%d saved=%v", c.done.Load(), repo.saved)
	}
}

func TestTooManyDeliveries(t *testing.T) {
	mustNotRun := func() *domain.OCRResult { t.Error("OCR must not run"); return succeed() }

	repo := &taskRepo{}
	c := run(repo, oneFileStorage{}, mustNotRun, 4, time.Minute)
	if c.done.Load() != 1 || len(repo.saved) != 1 || repo.saved[0] != "failed" {
		t.Errorf("done=%d saved=%v", c.done.Load(), repo.saved)
	}

	repo = &taskRepo{existing: &domain.OCRResult{Status: "completed", ProcessedAt: time.Now().Add(time.Hour)}}
	c = run(repo, oneFileStorage{}, mustNotRun, 4, time.Minute)
	if c.done.Load() != 1 || len(repo.saved) != 0 {
		t.Errorf("completed result must be kept: done=%d saved=%v", c.done.Load(), repo.saved)
	}
}

// 投入時刻のない古いメッセージでは、成功済みの結果を上書きしない。
func TestOldMessageKeepsCompletedResult(t *testing.T) {
	repo := &taskRepo{existing: &domain.OCRResult{Status: "completed", ProcessedAt: time.Now()}}
	completion := &fakeCompletion{}
	taskRunner{engine: "tesseract", ocrResultRepo: repo, maxDeliveries: 3}.handle(context.Background(),
		&domain.OCRTask{Filename: "a.png", StorageProvider: "s3", Attempts: 9, Completion: completion})
	if completion.done.Load() != 1 || len(repo.saved) != 0 {
		t.Errorf("done=%d saved=%v", completion.done.Load(), repo.saved)
	}
}
