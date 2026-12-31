package domain

import (
	"context"
	"path/filepath"
	"testing"
)

func TestFileMetadataRepositoryRoundTrip(t *testing.T) {
	original := dbPath
	dbPath = filepath.Join(t.TempDir(), "files.db")
	t.Cleanup(func() { dbPath = original })

	ctx := context.Background()
	repo, err := NewFileMetadataRepository(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.(*sqliteFileMetadataRepository).Close() })

	in := &FileMetadata{Filename: "a.txt", Namespace: "documents", Size: 3, StorageProvider: "s3", StoragePath: "documents/a.txt"}
	if err := repo.Create(ctx, in); err != nil {
		t.Fatal(err)
	}

	got, err := repo.FindByFilename(ctx, "a.txt", "s3")
	if err != nil || got == nil || got.StoragePath != in.StoragePath {
		t.Fatalf("FindByFilename = %+v, %v", got, err)
	}
	if other, err := repo.FindByFilename(ctx, "a.txt", "gcs"); err != nil || other != nil {
		t.Fatalf("other provider = %+v, %v; want nil, nil", other, err)
	}

	if err := repo.Delete(ctx, "a.txt", "s3"); err != nil {
		t.Fatal(err)
	}
	files, err := repo.ListByProvider(ctx, "s3")
	if err != nil || len(files) != 0 {
		t.Fatalf("ListByProvider after delete = %v, %v", files, err)
	}
}
