package application

import (
	"context"
	"errors"
	"log"
	"net"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// storageError は、保存先に届かないエラーを、呼び出し元が区別できるコードにする。
// それ以外はそのまま返す。
func storageError(err error) error {
	var netErr net.Error
	var code codes.Code
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		code = codes.DeadlineExceeded
	case errors.Is(err, context.Canceled):
		code = codes.Canceled
	case errors.As(err, &netErr):
		code = codes.Unavailable
	default:
		return err
	}
	log.Printf("storage request failed: %v", err)
	return status.Error(code, "storage request failed")
}
