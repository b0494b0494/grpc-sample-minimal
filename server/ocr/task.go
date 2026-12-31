package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"grpc-sample-minimal/server/domain"
)

// taskRunner は受け取ったタスクを処理し、結果を保存できたときだけ完了にする。
type taskRunner struct {
	engine            string
	ocrService        domain.OCRService
	ocrResultRepo     domain.OCRResultRepository
	fileMetadataRepo  domain.FileMetadataRepository
	getStorageService func(ctx context.Context, provider string) (domain.StorageService, error)

	extendEvery   time.Duration
	timeout       time.Duration
	maxDeliveries int
}

const (
	defaultExtendEvery   = 10 * time.Second
	defaultTaskTimeout   = 10 * time.Minute
	defaultMaxDeliveries = 3
)

func (r taskRunner) handle(ctx context.Context, task *domain.OCRTask) {
	var saved bool
	if task.Attempts > r.maxDeliveries {
		saved = r.giveUp(ctx, task)
	} else {
		stop := r.keepExtending(ctx, task)
		saved = r.process(ctx, task)
		stop() // Done の前に延長を止める
	}

	finish, action := task.Release, "release"
	if saved {
		finish, action = task.Done, "complete"
	}
	if err := finish(ctx); err != nil {
		log.Printf("Warning: failed to %s OCR task %s: %v", action, task.Filename, err)
	}
}

// giveUp は配信が多すぎるタスクを OCR せずに終わらせる。
func (r taskRunner) giveUp(ctx context.Context, task *domain.OCRTask) bool {
	result, err := r.ocrResultRepo.GetOCRResult(ctx, task.Filename, task.StorageProvider, r.engine)
	if err != nil {
		log.Printf("Warning: failed to read OCR result of %s: %v", task.Filename, err)
		return false
	}
	// 投入後に成功していれば、上書きしない。古いメッセージには投入時刻がない(ゼロ)
	if result != nil && result.Status == "completed" && !result.ProcessedAt.Before(task.EnqueuedAt) {
		return true
	}
	return saveFailedResult(ctx, task.Filename, task.StorageProvider, r.engine, r.ocrResultRepo,
		fmt.Errorf("gave up after %d deliveries", task.Attempts-1))
}

// keepExtending は処理中の期限を延ばし続ける。返す関数は停止を待つ。
func (r taskRunner) keepExtending(ctx context.Context, task *domain.OCRTask) func() {
	ctx, cancel := context.WithCancel(ctx)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(r.extendEvery)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// 途中で取り消すと Azure の PopReceipt が古くなるので、呼び出しは完了させる
				callCtx, done := context.WithTimeout(context.WithoutCancel(ctx), r.extendEvery)
				if err := task.Extend(callCtx); err != nil {
					log.Printf("Warning: failed to extend OCR task %s: %v", task.Filename, err)
				}
				done()
			}
		}
	}()
	return func() {
		cancel()
		<-stopped
	}
}

// process は時間の上限と panic の回復を付けて処理し、結果を保存できたかを返す。
func (r taskRunner) process(ctx context.Context, task *domain.OCRTask) bool {
	taskCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	done := make(chan bool, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				log.Printf("Panic during OCR processing of %s: %v", task.Filename, p)
				done <- saveFailedResult(ctx, task.Filename, task.StorageProvider, r.engine, r.ocrResultRepo,
					fmt.Errorf("panic in OCR processing: %v", p))
			}
		}()
		done <- processOCRTask(taskCtx, task.Filename, task.StorageProvider, r.engine,
			r.ocrService, r.ocrResultRepo, r.fileMetadataRepo, r.getStorageService)
	}()

	// Tesseract は context で止まらないので、待つのをやめる
	select {
	case saved := <-done:
		if saved {
			return true
		}
	case <-taskCtx.Done():
		// 上限と同時に保存が終わっていれば、その結果を使う
		select {
		case saved := <-done:
			if saved {
				return true
			}
		default:
		}
	}
	if ctx.Err() == nil && taskCtx.Err() == context.DeadlineExceeded {
		return saveFailedResult(ctx, task.Filename, task.StorageProvider, r.engine, r.ocrResultRepo,
			fmt.Errorf("OCR timed out after %s", r.timeout))
	}
	return false
}
