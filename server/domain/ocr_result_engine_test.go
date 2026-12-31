package domain

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"
	"time"
)

// 片方のエンジンが失敗しても、もう片方の成功した結果は残ること。
func TestEngineResultsAreIndependent(t *testing.T) {
	original := dbPath
	dbPath = filepath.Join(t.TempDir(), "ocr.db")
	t.Cleanup(func() { dbPath = original })

	ctx := context.Background()
	// 表はファイル情報の側の初期化で作られる
	if _, err := NewFileMetadataRepository(ctx); err != nil {
		t.Fatal(err)
	}
	repo, err := NewOCRResultRepository(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range []*OCRResult{
		{Filename: "a.png", StorageProvider: "s3", EngineName: "tesseract", Status: "completed", ProcessedAt: time.Now()},
		{Filename: "a.png", StorageProvider: "s3", EngineName: "easyocr", Status: "failed", Error: errors.New("boom"), ProcessedAt: time.Now()},
	} {
		if err := repo.SaveOCRResult(ctx, result); err != nil {
			t.Fatal(err)
		}
	}
	for engine, want := range map[string]string{"tesseract": "completed", "easyocr": "failed"} {
		got, err := repo.GetOCRResult(ctx, "a.png", "s3", engine)
		if err != nil || got == nil || got.Status != want {
			t.Errorf("%s: result = %+v, err = %v; want %s", engine, got, err, want)
		}
	}
}

type panicEngine struct{ OCREngine }

func (panicEngine) Name() string { return "tesseract" }

func (panicEngine) ProcessDocument(context.Context, string, io.Reader) (*OCRResult, error) {
	panic("boom")
}

// エンジンの goroutine の panic は、失敗した結果になること。
func TestEnginePanicBecomesFailedResult(t *testing.T) {
	service := NewOCRService()
	service.RegisterEngine(panicEngine{})
	results, err := service.ProcessDocument(context.Background(), "a.png", nil, []string{"tesseract"})
	if err != nil || results["tesseract"] == nil || results["tesseract"].Status != "failed" {
		t.Fatalf("results = %v, err = %v", results, err)
	}
}
