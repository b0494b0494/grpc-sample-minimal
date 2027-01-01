package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sync"
)

const sessionCookie = "grpc_sample_session"

// Auth は、合言葉でログインしたブラウザだけに /api/ を使わせる。
// セッションはメモリに持つので、webapp を再起動するとログインし直しになる。
type Auth struct {
	password [sha256.Size]byte
	mu       sync.Mutex
	sessions map[string]bool
}

func NewAuth(password string) (*Auth, error) {
	if password == "" {
		return nil, errors.New("WEB_AUTH_TOKEN is empty")
	}
	return &Auth{password: sha256.Sum256([]byte(password)), sessions: map[string]bool{}}, nil
}

// Protect は、別のオリジンからの変更と、ログインしていないリクエストを拒否する。
func (a *Auth) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
			WriteJSONError(w, "Cross-origin request", http.StatusForbidden)
			return
		}
		if r.URL.Path != "/api/login" && !a.loggedIn(r) {
			WriteJSONError(w, "Login required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sameOrigin は Origin がないリクエストも通す。ブラウザは別オリジンへの
// POST と DELETE に必ず Origin を付けるので、ないのはブラウザ以外からの呼び出し。
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host == r.Host
}

func (a *Auth) loggedIn(r *http.Request) bool {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessions[cookie.Value]
}

func (a *Auth) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		WriteJSONError(w, "Invalid request", http.StatusBadRequest)
		return
	}
	given := sha256.Sum256([]byte(body.Password))
	if subtle.ConstantTimeCompare(given[:], a.password[:]) != 1 {
		WriteJSONError(w, "Wrong password", http.StatusUnauthorized)
		return
	}
	id := rand.Text()
	a.mu.Lock()
	a.sessions[id] = true
	a.mu.Unlock()
	// HTTP で使うサンプルなので Secure は付けない
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}

func (a *Auth) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		a.mu.Lock()
		delete(a.sessions, cookie.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}

// SessionHandler は Protect の内側で使う。ここまで届けばログイン済み。
func (a *Auth) SessionHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
