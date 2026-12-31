package main

import (
	"context"
	"io"
	"io/fs"
	"testing"

	"grpc-sample-minimal/server/domain"
)

type missingStorage struct{ domain.StorageService }

func (missingStorage) DownloadFile(context.Context, string) (io.Reader, error) {
	return nil, fs.ErrNotExist
}

type emptyMetadata struct{ domain.FileMetadataRepository }

func (emptyMetadata) FindByFilename(context.Context, string, string) (*domain.FileMetadata, error) {
	return nil, nil
}

type unusedOCR struct {
	domain.OCRService
	t *testing.T
}

func (o unusedOCR) ProcessDocument(context.Context, string, io.Reader, []string) (map[string]*domain.OCRResult, error) {
	o.t.Error("OCR must not run when the download failed")
	return nil, nil
}

// ファイル情報の DB があっても、ダウンロードの失敗を見逃さないこと。
func TestDownloadFailureWithMetadataRepo(t *testing.T) {
	repo := &recordingRepo{}
	processOCRTask(context.Background(), "a.png", "s3", "tesseract", unusedOCR{t: t}, repo, emptyMetadata{},
		func(context.Context, string) (domain.StorageService, error) { return missingStorage{}, nil })
	if len(repo.saved) != 1 || repo.saved[0] != "failed" {
		t.Fatalf("saved statuses = %v, want [failed]", repo.saved)
	}
}
