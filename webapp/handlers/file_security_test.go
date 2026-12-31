package handlers

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"
	pb "grpc-sample-minimal/proto"
)

func TestPreviewNeverServesScriptableTypes(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	pb.RegisterGreeterServer(srv, fileServer{})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	original := grpcAddress
	grpcAddress = lis.Addr().String()
	t.Cleanup(func() { grpcAddress = original })

	for _, name := range []string{"a.html", "a.HTML", "a.xml"} {
		rec := httptest.NewRecorder()
		DownloadFileHandler(rec, httptest.NewRequest(http.MethodGet, "/api/download-file?preview=true&filename="+name, nil))
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
			t.Errorf("%s: Content-Type = %q, want text/plain", name, got)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q, want nosniff", name, got)
		}
	}
}

// 別のサイトのフォームは POST を送れるので、削除は DELETE だけにする。
func TestDeleteRejectsPost(t *testing.T) {
	rec := httptest.NewRecorder()
	DeleteFileHandler(rec, httptest.NewRequest(http.MethodPost, "/api/delete-file?filename=a.txt", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}
