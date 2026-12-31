package main

import (
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"grpc-sample-minimal/webapp/handlers"
)

const (
	webPort = ":8080"
)

// spaHandler はビルド済みのフロントエンドを配信する。
// /greet のような画面のパスはファイルがないので、index.html を返す。
func spaHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		if filepath.Ext(clean) == "" && !strings.HasPrefix(clean, "/api/") {
			if _, err := os.Stat(filepath.Join(dir, clean)); errors.Is(err, fs.ErrNotExist) {
				http.ServeFile(w, r, filepath.Join(dir, "index.html"))
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

func main() {
	http.Handle("/", spaHandler("webapp/build"))

	http.HandleFunc("/api/greet", handlers.GreetHandler)
	http.HandleFunc("/api/stream-counter", handlers.StreamCounterHandler)
	http.HandleFunc("/api/chat-stream", handlers.ChatStreamHandler)
	http.HandleFunc("/api/send-chat", handlers.SendChatHandler)
	http.HandleFunc("/api/upload-file", handlers.UploadFileHandler)
	http.HandleFunc("/api/download-file", handlers.DownloadFileHandler)
	http.HandleFunc("/api/list-files", handlers.ListFilesHandler)
	http.HandleFunc("/api/delete-file", handlers.DeleteFileHandler)
	// OCR related endpoints
	http.HandleFunc("/api/process-ocr", handlers.ProcessOCRHandler)
	http.HandleFunc("/api/get-ocr-result", handlers.GetOCRResultHandler)
	http.HandleFunc("/api/list-ocr-results", handlers.ListOCRResultsHandler)
	http.HandleFunc("/api/compare-ocr-results", handlers.CompareOCRResultsHandler)

	log.Printf("Web server listening on port %s", webPort)
	log.Fatal(http.ListenAndServe(webPort, nil))
}
