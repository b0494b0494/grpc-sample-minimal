package handlers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	pb "grpc-sample-minimal/proto"
)

func DownloadFileHandler(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("filename")
	provider := r.URL.Query().Get("storageProvider")
	preview := r.URL.Query().Get("preview") == "true" // Check if this is a preview request

	if filename == "" {
		WriteJSONError(w, "Filename is required", http.StatusBadRequest)
		return
	}

	c, conn, err := GetGrpcClient(r.Context())
	if err != nil {
		WriteJSONError(w, "Failed to connect to gRPC server", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", GetAuthToken())

	stream, err := c.DownloadFile(ctx, &pb.FileDownloadRequest{Filename: filename, StorageProvider: provider})
	if err != nil {
		WriteJSONError(w, "Failed to open download stream", http.StatusInternalServerError)
		return
	}

	// ヘッダーを書く前に最初の受信をして、失敗を状態コードで返す
	chunk, err := stream.Recv()
	if err != nil && !errors.Is(err, io.EOF) {
		if status.Code(err) == codes.NotFound {
			WriteJSONError(w, "File not found", http.StatusNotFound)
			return
		}
		log.Printf("download failed: %v", err)
		WriteJSONError(w, "Failed to download file", http.StatusInternalServerError)
		return
	}

	// Set appropriate Content-Type based on file extension
	contentType := "application/octet-stream"
	if preview {
		// Determine content type for preview
		// スクリプトを実行できる型(HTML、XML)は text/plain にする
		switch strings.ToLower(filepath.Ext(filename)) {
		case ".pdf":
			contentType = "application/pdf"
		case ".png":
			contentType = "image/png"
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".gif":
			contentType = "image/gif"
		case ".json":
			contentType = "application/json"
		case ".txt", ".xml", ".html":
			contentType = "text/plain; charset=utf-8"
		}
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")

	// Set Content-Disposition: inline for preview, attachment for download
	if preview {
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", filename))
	} else {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	}

	for err == nil {
		if _, werr := w.Write(chunk.GetContent()); werr != nil {
			return
		}
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		chunk, err = stream.Recv()
	}
	if !errors.Is(err, io.EOF) {
		// 送信済みなので状態コードは変えられない。接続を切って途中切れを伝える。
		log.Printf("download interrupted: %v", err)
		panic(http.ErrAbortHandler)
	}
}
