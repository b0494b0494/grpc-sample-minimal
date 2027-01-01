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

// newHandler は画面と API の経路を組み立てる。/api/ は全体を認証の内側に置く。
func newHandler(auth *handlers.Auth, staticDir string) http.Handler {
	api := http.NewServeMux()
	api.HandleFunc("/api/login", auth.LoginHandler)
	api.HandleFunc("/api/logout", auth.LogoutHandler)
	api.HandleFunc("/api/session", auth.SessionHandler)
	api.HandleFunc("/api/greet", handlers.GreetHandler)
	api.HandleFunc("/api/stream-counter", handlers.StreamCounterHandler)
	api.HandleFunc("/api/chat-stream", handlers.ChatStreamHandler)
	api.HandleFunc("/api/send-chat", handlers.SendChatHandler)
	api.HandleFunc("/api/upload-file", handlers.UploadFileHandler)
	api.HandleFunc("/api/download-file", handlers.DownloadFileHandler)
	api.HandleFunc("/api/list-files", handlers.ListFilesHandler)
	api.HandleFunc("/api/delete-file", handlers.DeleteFileHandler)
	api.HandleFunc("/api/process-ocr", handlers.ProcessOCRHandler)
	api.HandleFunc("/api/get-ocr-result", handlers.GetOCRResultHandler)
	api.HandleFunc("/api/list-ocr-results", handlers.ListOCRResultsHandler)
	api.HandleFunc("/api/compare-ocr-results", handlers.CompareOCRResultsHandler)

	mux := http.NewServeMux()
	mux.Handle("/api/", auth.Protect(api))
	mux.Handle("/", spaHandler(staticDir))
	return mux
}

func main() {
	auth, err := handlers.NewAuth(os.Getenv("WEB_AUTH_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Web server listening on port %s", webPort)
	log.Fatal(http.ListenAndServe(webPort, newHandler(auth, "webapp/build")))
}
