package handlers

import (
	"testing"
	"time"
)

func TestBroadcastChatDoesNotBlockOnStuckClient(t *testing.T) {
	stuck := make(chan string)
	RegisterChatClient(stuck)

	done := make(chan struct{})
	go func() {
		BroadcastChat("hello")
		close(done)
	}()

	select {
	case <-done:
		UnregisterChatClient(stuck)
	case <-time.After(time.Second):
		<-stuck // 止まった goroutine を解放する
		t.Fatal("BroadcastChat blocked on a client that is not reading")
	}
}
