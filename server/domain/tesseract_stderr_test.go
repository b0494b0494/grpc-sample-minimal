package domain

import (
	"context"
	"image"
	"sync"
	"syscall"
	"testing"
)

// gosseract は初期化中に標準エラーを /dev/null に向ける。
// 並行に実行しても、標準エラー(ログの出力先)が元のままであること。
func TestConcurrentTesseractKeepsStderr(t *testing.T) {
	var before, after syscall.Stat_t
	if err := syscall.Fstat(2, &before); err != nil {
		t.Fatal(err)
	}
	// 壊れた場合も、後のテストのために戻す
	saved, err := syscall.Dup(2)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = syscall.Dup2(saved, 2)
		_ = syscall.Close(saved)
	}()

	engine := NewTesseractEngine("eng")
	img := image.NewGray(image.Rect(0, 0, 60, 30))
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 10 {
				_, _, _ = engine.ProcessImage(context.Background(), img)
			}
		})
	}
	wg.Wait()

	if err := syscall.Fstat(2, &after); err != nil {
		t.Fatal(err)
	}
	if before.Dev != after.Dev || before.Ino != after.Ino || before.Rdev != after.Rdev {
		t.Fatal("stderr was redirected by concurrent OCR")
	}
}
