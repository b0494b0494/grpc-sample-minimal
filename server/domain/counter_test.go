package domain

import (
	"context"
	"testing"
	"time"

	pb "grpc-sample-minimal/proto"
)

type countingStream struct {
	pb.Greeter_StreamCounterServer
	sent int
}

func (s *countingStream) Send(*pb.CounterReply) error { s.sent++; return nil }

func TestStreamCounterDoesNotWaitAfterLastReply(t *testing.T) {
	stream := &countingStream{}
	start := time.Now()
	if err := NewGreeterService().StreamCounter(context.Background(), 2, stream); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); stream.sent != 2 || elapsed > 1500*time.Millisecond {
		t.Fatalf("sent = %d, elapsed = %v; want 2 replies with one 1s gap", stream.sent, elapsed)
	}
}
