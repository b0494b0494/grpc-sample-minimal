package main

import (
	"context"
	"errors"
	"io"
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
	saved []string
}

func (r *recordingRepo) SaveOCRResult(_ context.Context, result *domain.OCRResult) error {
	r.saved = append(r.saved, result.Status)
	return nil
}

type oneFileStorage struct{ domain.StorageService }

func (oneFileStorage) DownloadFile(context.Context, string) (io.Reader, error) {
	return strings.NewReader("x"), nil
}

func TestProcessOCRTaskKeepsFailedStatus(t *testing.T) {
	repo := &recordingRepo{}
	processOCRTask(context.Background(), "a.png", "s3", failingOCR{}, repo, nil,
		func(context.Context, string) (domain.StorageService, error) { return oneFileStorage{}, nil })
	if len(repo.saved) != 1 || repo.saved[0] != "failed" {
		t.Fatalf("saved statuses = %v, want [failed]", repo.saved)
	}
}
