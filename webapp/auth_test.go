package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"grpc-sample-minimal/webapp/handlers"
)

var apiRoutes = []string{
	"greet", "stream-counter", "chat-stream", "send-chat", "upload-file", "download-file",
	"list-files", "delete-file", "process-ocr", "get-ocr-result", "list-ocr-results",
	"compare-ocr-results", "session", "logout", "unknown",
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	auth, err := handlers.NewAuth("pass")
	if err != nil {
		t.Fatal(err)
	}
	return newHandler(auth, t.TempDir())
}

func serve(h http.Handler, method, path, body, origin string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(body))
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func login(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	rec := serve(h, http.MethodPost, "/api/login", `{"password":"pass"}`, "http://localhost:8080", nil)
	if rec.Code != http.StatusNoContent || len(rec.Result().Cookies()) != 1 {
		t.Fatalf("login = %d, cookies %v", rec.Code, rec.Result().Cookies())
	}
	return rec.Result().Cookies()[0]
}

func TestEmptyPasswordIsRejected(t *testing.T) {
	if _, err := handlers.NewAuth(""); err == nil {
		t.Fatal("empty password was accepted")
	}
}

func TestAPIRequiresSession(t *testing.T) {
	h := newTestHandler(t)
	forged := &http.Cookie{Name: "grpc_sample_session", Value: "pass"}
	for _, route := range apiRoutes {
		for _, cookie := range []*http.Cookie{nil, forged} {
			if rec := serve(h, http.MethodGet, "/api/"+route, "", "", cookie); rec.Code != http.StatusUnauthorized {
				t.Errorf("%s: status = %d, want 401", route, rec.Code)
			}
		}
	}
}

func TestLoginAndLogout(t *testing.T) {
	h := newTestHandler(t)

	wrong := serve(h, http.MethodPost, "/api/login", `{"password":"nope"}`, "", nil)
	if wrong.Code != http.StatusUnauthorized || len(wrong.Result().Cookies()) != 0 {
		t.Fatalf("wrong password = %d, cookies %v", wrong.Code, wrong.Result().Cookies())
	}

	cookie := login(t, h)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Value == "pass" {
		t.Fatalf("unsafe cookie: %+v", cookie)
	}
	if rec := serve(h, http.MethodGet, "/api/session", "", "", cookie); rec.Code != http.StatusNoContent {
		t.Fatalf("session = %d", rec.Code)
	}
	if rec := serve(h, http.MethodPost, "/api/logout", "", "http://localhost:8080", cookie); rec.Code != http.StatusNoContent {
		t.Fatalf("logout = %d", rec.Code)
	}
	if rec := serve(h, http.MethodGet, "/api/session", "", "", cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("session after logout = %d", rec.Code)
	}
}

func TestOtherOriginCannotChangeState(t *testing.T) {
	h := newTestHandler(t)
	cookie := login(t, h)
	for _, origin := range []string{"http://localhost:9999", "http://example.com", "null"} {
		for method, path := range map[string]string{
			http.MethodDelete: "/api/delete-file?filename=a.txt",
			http.MethodPost:   "/api/logout",
		} {
			if rec := serve(h, method, path, "", origin, cookie); rec.Code != http.StatusForbidden {
				t.Errorf("%s from %s = %d, want 403", method, origin, rec.Code)
			}
		}
	}
	if rec := serve(h, http.MethodGet, "/api/session", "", "", cookie); rec.Code != http.StatusNoContent {
		t.Fatalf("session = %d", rec.Code)
	}
}
