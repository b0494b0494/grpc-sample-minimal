package domain

import (
	"context"
	"testing"
)

func TestSayHello(t *testing.T) {
	got, err := NewGreeterService().SayHello(context.Background(), "Go")
	if err != nil || got != "Hello Go" {
		t.Fatalf("SayHello = %q, %v", got, err)
	}
}
