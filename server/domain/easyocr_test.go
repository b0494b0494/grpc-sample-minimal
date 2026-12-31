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
