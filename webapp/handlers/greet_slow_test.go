package handlers

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	pb "grpc-sample-minimal/proto"
)

type slowGreeter struct{ pb.UnimplementedGreeterServer }

func (slowGreeter) SayHello(_ context.Context, in *pb.HelloRequest) (*pb.HelloReply, error) {
	time.Sleep(1500 * time.Millisecond)
	return &pb.HelloReply{Message: "Hello " + in.GetName()}, nil
}

func TestGreetHandlerToleratesSlowServer(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	pb.RegisterGreeterServer(srv, slowGreeter{})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	original := grpcAddress
	grpcAddress = lis.Addr().String()
	t.Cleanup(func() { grpcAddress = original })

	rec := httptest.NewRecorder()
	GreetHandler(rec, httptest.NewRequest(http.MethodPost, "/api/greet", strings.NewReader(`{"name":"slow"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
