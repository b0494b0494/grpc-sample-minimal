package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"

	"cloud.google.com/go/storage"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "grpc-sample-minimal/proto"
	"grpc-sample-minimal/server/domain"
)

type failingStorage struct {
	domain.StorageService
	err error
}

func (s failingStorage) DownloadFile(context.Context, string) (io.Reader, error) { return nil, s.err }

type downloadStream struct{ pb.Greeter_DownloadFileServer }

func (downloadStream) Context() context.Context { return context.Background() }

func TestDownloadFileReturnsNotFound(t *testing.T) {
	for name, tt := range map[string]struct {
		err  error
		want codes.Code
	}{
		"s3":    {fmt.Errorf("download: %w", &s3types.NoSuchKey{}), codes.NotFound},
		"gcs":   {fmt.Errorf("open: %w", storage.ErrObjectNotExist), codes.NotFound},
		"other": {errors.New("boom"), codes.Unknown},
	} {
		service := &ApplicationService{storageService: failingStorage{err: tt.err}}
		err := service.DownloadFile(&pb.FileDownloadRequest{Filename: "a.txt", StorageProvider: "s3"}, downloadStream{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("%s: code = %v, want %v", name, got, tt.want)
		}
	}
}
