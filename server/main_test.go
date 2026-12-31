package main

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuthInterceptor(t *testing.T) {
	original := authToken
	authToken = "test-token"
	t.Cleanup(func() { authToken = original })

	tests := []struct {
		name string
		md   metadata.MD
		want codes.Code
	}{
		{"no metadata", nil, codes.Unauthenticated},
		{"missing header", metadata.Pairs(), codes.Unauthenticated},
		{"wrong token", metadata.Pairs("authorization", "wrong"), codes.Unauthenticated},
		{"valid token", metadata.Pairs("authorization", "test-token"), codes.OK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.md != nil {
				ctx = metadata.NewIncomingContext(ctx, tt.md)
			}
			handler := func(context.Context, interface{}) (interface{}, error) { return "ok", nil }
			_, err := authInterceptor(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/proto.Greeter/SayHello"}, handler)
			if got := status.Code(err); got != tt.want {
				t.Fatalf("code = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRequireAuthToken(t *testing.T) {
	if err := requireAuthToken(""); err == nil {
		t.Fatal("empty token must be rejected")
	}
	if err := requireAuthToken("test-token"); err != nil {
		t.Fatalf("set token must be accepted: %v", err)
	}
}

func TestListenAddress(t *testing.T) {
	for env, want := range map[string]string{"": defaultPort, "6000": ":6000"} {
		if got := listenAddress(env); got != want {
			t.Errorf("listenAddress(%q) = %q, want %q", env, got, want)
		}
	}
}
