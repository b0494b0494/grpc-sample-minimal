package application

import (
	"context"
	"fmt"
	"io"
	"net"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "grpc-sample-minimal/proto"
	"grpc-sample-minimal/server/domain"
)

type unreachableStorage struct{ domain.StorageService }

func (unreachableStorage) DownloadFile(context.Context, string) (io.Reader, error) {
	return nil, fmt.Errorf("download: %w", &net.OpError{Op: "dial", Err: fmt.Errorf("connection refused")})
}

func TestUnreachableStorageIsUnavailable(t *testing.T) {
	service := &ApplicationService{storageService: unreachableStorage{}}
	err := service.DownloadFile(&pb.FileDownloadRequest{Filename: "a.txt"}, downloadStream{})
	if got := status.Code(err); got != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", got)
	}
}
