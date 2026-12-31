package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"

	"grpc-sample-minimal/server/domain"
)

type failingOCR struct{ domain.OCRService }

func (failingOCR) ProcessDocument(context.Context, string, io.Reader, []string) (map[string]*domain.OCRResult, error) {
	return map[string]*domain.OCRResult{
		"tesseract": {EngineName: "tesseract", Status: "failed", Error: errors.New("boom")},
	}, nil
}

type recordingRepo struct {
	domain.OCRResultRepository
	saved   []string
	engines []string
}

func (r *recordingRepo) SaveOCRResult(_ context.Context, result *domain.OCRResult) error {
	r.saved = append(r.saved, result.Status)
	r.engines = append(r.engines, result.EngineName)
	return nil
}

type oneFileStorage struct{ domain.StorageService }

func (oneFileStorage) DownloadFile(context.Context, string) (io.Reader, error) {
	return strings.NewReader("x"), nil
}

func TestProcessOCRTaskKeepsFailedStatus(t *testing.T) {
	repo := &recordingRepo{}
	processOCRTask(context.Background(), "a.png", "s3", "tesseract", failingOCR{}, repo, nil,
		func(context.Context, string) (domain.StorageService, error) { return oneFileStorage{}, nil })
	if len(repo.saved) != 1 || repo.saved[0] != "failed" {
		t.Fatalf("saved statuses = %v, want [failed]", repo.saved)
	}
}

type failingDownload struct{ domain.StorageService }

func (failingDownload) DownloadFile(context.Context, string) (io.Reader, error) {
	return nil, fs.ErrNotExist
}

func (r *recordingRepo) LogError(context.Context, string, string, string, string, string) error {
	return nil
}

// ダウンロードの失敗も、担当するエンジンの名前で保存する。
func TestDownloadFailureIsSavedUnderOwnEngine(t *testing.T) {
	repo := &recordingRepo{}
	processOCRTask(context.Background(), "a.png", "s3", "easyocr", failingOCR{}, repo, nil,
		func(context.Context, string) (domain.StorageService, error) { return failingDownload{}, nil })
	if len(repo.engines) != 1 || repo.engines[0] != "easyocr" {
		t.Fatalf("saved engines = %v, want [easyocr]", repo.engines)
	}
}
