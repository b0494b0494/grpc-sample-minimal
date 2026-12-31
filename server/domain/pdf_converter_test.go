package domain

import (
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestPNG(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
}

// 別の変換が残したページを拾わないこと。pdftoppm は偽のスクリプトに置き換える。
func TestConvertPDFToImagesIgnoresOtherFiles(t *testing.T) {
	bin, tmp := t.TempDir(), t.TempDir()
	page := filepath.Join(bin, "page.png")
	writeTestPNG(t, page)
	script := "#!/bin/sh\nfor last; do :; done\n/bin/cp '" + page + "' \"$last-1.png\"\n"
	if err := os.WriteFile(filepath.Join(bin, "pdftoppm"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("TMPDIR", tmp)
	writeTestPNG(t, filepath.Join(tmp, "pdf_page-9.png"))

	images, err := NewPDFConverter().ConvertPDFToImages(context.Background(), strings.NewReader("%PDF-1.4"))
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 1 {
		t.Fatalf("got %d pages, want 1", len(images))
	}
}

// 全ページの OCR に失敗したら completed にしない。
func TestProcessPDFFailsWhenEveryPageFails(t *testing.T) {
	bin := t.TempDir()
	page := filepath.Join(bin, "page.png")
	writeTestPNG(t, page)
	script := "#!/bin/sh\nfor last; do :; done\n/bin/cp '" + page + "' \"$last-1.png\"\n"
	if err := os.WriteFile(filepath.Join(bin, "pdftoppm"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	engine := &tesseractEngine{language: "no-such-language"}
	result, err := engine.processPDF(context.Background(), "a.pdf", strings.NewReader("%PDF-1.4"), &OCRResult{})
	if err == nil || result.Status != "failed" || result.Error == nil {
		t.Fatalf("status = %q, err = %v; want failed", result.Status, err)
	}
}
