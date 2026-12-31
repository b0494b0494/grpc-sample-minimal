package application

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "grpc-sample-minimal/proto"
	"grpc-sample-minimal/server/domain"
)

type untouchableStorage struct {
	domain.StorageService
	t *testing.T
}

func (s untouchableStorage) DeleteFile(context.Context, string) error {
	s.t.Error("default storage must not be used for another provider")
	return nil
}

type noopFileRepo struct{ domain.FileMetadataRepository }

func (noopFileRepo) Delete(context.Context, string, string) error { return nil }

func TestDeleteFileDoesNotFallBackToDefaultStorage(t *testing.T) {
	service := &ApplicationService{storageService: untouchableStorage{t: t}, fileRepo: noopFileRepo{}}
	_, err := service.DeleteFile(context.Background(), &pb.DeleteFileRequest{Filename: "a.txt", StorageProvider: "GCS"})
	if got := status.Code(err); got != codes.InvalidArgument {
		t.Fatalf("code = %v, want InvalidArgument", got)
	}
}

// 接続情報がなくて準備できない保存先は、別の保存先で代用しない。
func TestDeleteFileFailsWhenProviderCannotBeCreated(t *testing.T) {
	service := &ApplicationService{storageService: untouchableStorage{t: t}, fileRepo: noopFileRepo{}}
	_, err := service.DeleteFile(context.Background(), &pb.DeleteFileRequest{Filename: "a.txt", StorageProvider: "azure"})
	if got := status.Code(err); got != codes.FailedPrecondition {
		t.Fatalf("code = %v, want FailedPrecondition", got)
	}
}
