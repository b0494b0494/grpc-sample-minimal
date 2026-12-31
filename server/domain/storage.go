package domain

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"cloud.google.com/go/storage"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/bloberror"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	pb "grpc-sample-minimal/proto"
)

type StorageService interface {
	UploadFile(ctx context.Context, filename string, content io.Reader) (*pb.FileUploadStatus, error)
	DownloadFile(ctx context.Context, filename string) (io.Reader, error)
	DownloadFileByPath(ctx context.Context, storagePath string) (io.Reader, error) // ???storage_path???????
	ListFiles(ctx context.Context) ([]*pb.FileInfo, error)
	DeleteFile(ctx context.Context, filename string) error
}

// GetFileNamespace returns the namespace prefix based on file extension
// Returns: "documents/", "images/", "media/", or "others/"
func GetFileNamespace(filename string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))

	// Document file extensions
	documentExts := map[string]bool{
		"pdf": true, "doc": true, "docx": true, "txt": true, "md": true,
		"xls": true, "xlsx": true, "ppt": true, "pptx": true, "csv": true,
		"rtf": true, "odt": true, "ods": true, "odp": true,
	}

	// Image file extensions (static images for OCR)
	imageExts := map[string]bool{
		"jpg": true, "jpeg": true, "png": true, "gif": true, "webp": true,
		"bmp": true, "svg": true, "ico": true,
	}

	// Media file extensions (videos and audio only, images are separated)
	mediaExts := map[string]bool{
		// Videos
		"mp4": true, "avi": true, "mov": true, "mkv": true, "webm": true,
		"flv": true, "wmv": true, "m4v": true,
		// Audio
		"mp3": true, "wav": true, "flac": true, "aac": true, "ogg": true,
		"m4a": true, "wma": true,
	}

	if documentExts[ext] {
		return "documents/"
	}
	if imageExts[ext] {
		return "images/"
	}
	if mediaExts[ext] {
		return "media/"
	}
	return "others/"
}

// BuildStoragePath constructs the full storage path with namespace prefix
func BuildStoragePath(filename string) string {
	namespace := GetFileNamespace(filename)
	// Remove any existing namespace prefixes to avoid duplication
	filename = strings.TrimPrefix(filename, "documents/")
	filename = strings.TrimPrefix(filename, "images/")
	filename = strings.TrimPrefix(filename, "media/")
	filename = strings.TrimPrefix(filename, "others/")
	return namespace + filename
}

// IsNotFound は、保存先に対象のファイルがないことを表すエラーかを返す。
func IsNotFound(err error) bool {
	var noSuchKey *s3types.NoSuchKey
	return errors.As(err, &noSuchKey) ||
		errors.Is(err, storage.ErrObjectNotExist) ||
		errors.Is(err, fs.ErrNotExist) ||
		bloberror.HasCode(err, bloberror.BlobNotFound)
}
