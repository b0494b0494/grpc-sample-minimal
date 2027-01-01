package handlers

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pb "grpc-sample-minimal/proto"
)

type failingServer struct {
	pb.UnimplementedGreeterServer
	code codes.Code
}

func (s failingServer) err() error { return status.Error(s.code, "detail from server") }

func (s failingServer) UploadFile(stream pb.Greeter_UploadFileServer) error {
	for {
		if _, err := stream.Recv(); err == io.EOF {
			return s.err()
		} else if err != nil {
			return err
		}
	}
}

func (s failingServer) DownloadFile(*pb.FileDownloadRequest, pb.Greeter_DownloadFileServer) error {
	return s.err()
}

func (s failingServer) ListFiles(context.Context, *pb.FileListRequest) (*pb.FileListResponse, error) {
	return nil, s.err()
}

func (s failingServer) DeleteFile(context.Context, *pb.DeleteFileRequest) (*pb.DeleteFileResponse, error) {
	return nil, s.err()
}

func uploadRequest() *http.Request {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("uploadFile", "a.txt")
	_, _ = part.Write([]byte("data"))
	_ = form.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/upload-file", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return req
}

func TestFileHandlersMapGRPCCodesToHTTP(t *testing.T) {
	original := grpcAddress
	t.Cleanup(func() { grpcAddress = original })

	for code, want := range map[codes.Code]int{
		codes.InvalidArgument:    http.StatusBadRequest,
		codes.NotFound:           http.StatusNotFound,
		codes.FailedPrecondition: http.StatusServiceUnavailable,
		codes.Unavailable:        http.StatusServiceUnavailable,
		codes.DeadlineExceeded:   http.StatusGatewayTimeout,
		codes.Unknown:            http.StatusInternalServerError,
	} {
		lis, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		srv := grpc.NewServer()
		pb.RegisterGreeterServer(srv, failingServer{code: code})
		go func() { _ = srv.Serve(lis) }()
		grpcAddress = lis.Addr().String()

		for name, call := range map[string]func(http.ResponseWriter){
			"upload": func(w http.ResponseWriter) { UploadFileHandler(w, uploadRequest()) },
			"download": func(w http.ResponseWriter) {
				DownloadFileHandler(w, httptest.NewRequest(http.MethodGet, "/?filename=a.txt", nil))
			},
			"list": func(w http.ResponseWriter) { ListFilesHandler(w, httptest.NewRequest(http.MethodGet, "/", nil)) },
			"delete": func(w http.ResponseWriter) {
				DeleteFileHandler(w, httptest.NewRequest(http.MethodDelete, "/?filename=a.txt", nil))
			},
		} {
			rec := httptest.NewRecorder()
			call(rec)
			if rec.Code != want {
				t.Errorf("%s %v: status = %d, want %d", name, code, rec.Code, want)
			}
			if code == codes.Unknown && strings.Contains(rec.Body.String(), "detail from server") {
				t.Errorf("%s: internal detail leaked: %s", name, rec.Body)
			}
		}
		srv.Stop()
	}
}
