package handlers

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pb "grpc-sample-minimal/proto"
)

type fileServer struct{ pb.UnimplementedGreeterServer }

func (fileServer) DownloadFile(req *pb.FileDownloadRequest, stream pb.Greeter_DownloadFileServer) error {
	switch req.GetFilename() {
	case "missing.txt":
		return status.Error(codes.NotFound, "no such file")
	case "broken.txt":
		return status.Error(codes.Internal, "storage is down")
	}
	return stream.Send(&pb.FileChunk{Content: []byte("data")})
}

func TestDownloadFileHandlerReportsErrors(t *testing.T) {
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

	for name, want := range map[string]int{
		"ok.txt":      http.StatusOK,
		"missing.txt": http.StatusNotFound,
		"broken.txt":  http.StatusInternalServerError,
	} {
		rec := httptest.NewRecorder()
		DownloadFileHandler(rec, httptest.NewRequest(http.MethodGet, "/api/download-file?filename="+name, nil))
		if rec.Code != want {
			t.Errorf("%s: status = %d, want %d", name, rec.Code, want)
		}
	}
}
