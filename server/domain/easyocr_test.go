package domain

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// 標準エラーに警告が出ても、標準出力の JSON を読めること。
func TestCallEasyOCRIgnoresStderr(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\necho 'UserWarning: something' >&2\necho '{\"text\":\"hello\",\"confidence\":0.5}'\n"
	if err := os.WriteFile(filepath.Join(bin, "python3"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	engine := &easyOCREngine{languages: []string{"en"}}
	text, confidence, err := engine.callEasyOCR(context.Background(), "a.png")
	if err != nil || text != "hello" || confidence != 0.5 {
		t.Fatalf("text = %q, confidence = %v, err = %v", text, confidence, err)
	}
}

// EasyOCR は CPU とメモリを多く使うので、同時に1つしか起動しないこと。
func TestEasyOCRRunsOneAtATime(t *testing.T) {
	bin := t.TempDir()
	lock := filepath.Join(bin, "lock")
	script := "#!/bin/sh\n/bin/mkdir " + lock + " || exit 1\n/bin/sleep 0.2\n/bin/rmdir " + lock + "\necho '{\"text\":\"ok\",\"confidence\":1}'\n"
	if err := os.WriteFile(filepath.Join(bin, "python3"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	engine := &easyOCREngine{languages: []string{"en"}}
	errs := make(chan error, 3)
	for range 3 {
		go func() {
			_, _, err := engine.callEasyOCR(context.Background(), "a.png")
			errs <- err
		}()
	}
	for range 3 {
		if err := <-errs; err != nil {
			t.Errorf("EasyOCR ran concurrently: %v", err)
		}
	}
}
