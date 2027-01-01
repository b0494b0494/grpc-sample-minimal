package handlers

import (
	"log"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// writeGRPCError は gRPC サーバーのエラーを、原因に合う状態コードで返す。
// 詳細はログにだけ残し、応答には含めない(利用者の指定の誤りを除く)。
func writeGRPCError(w http.ResponseWriter, err error, fallback string) {
	log.Printf("%s: %v", fallback, err)
	switch st := status.Convert(err); st.Code() {
	case codes.InvalidArgument:
		WriteJSONError(w, st.Message(), http.StatusBadRequest)
	case codes.NotFound:
		WriteJSONError(w, "File not found", http.StatusNotFound)
	case codes.FailedPrecondition, codes.Unavailable:
		WriteJSONError(w, "Storage is unavailable", http.StatusServiceUnavailable)
	case codes.DeadlineExceeded:
		WriteJSONError(w, "Storage did not respond in time", http.StatusGatewayTimeout)
	default:
		WriteJSONError(w, fallback, http.StatusInternalServerError)
	}
}
