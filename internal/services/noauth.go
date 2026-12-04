package services

// Río360 fork: SEOnaut without its own login.
//
// The app runs behind Cloudflare Access, which already authenticates every
// visitor. Every request is served as a single fixed team user, created on
// first use with an unusable password. Sign-in, sign-up, sign-out and the
// password/delete-account pages redirect to "/".
//
// The whole change lives in this file, plus two one-line hooks:
//   - CookieSession.Auth delegates to noAuth (cookie_session.go)
//   - the HTTP server is wrapped with NoAuthRedirects (routes/app.go)
//
// Environment:
//   SEONAUT_FIXED_USER_EMAIL  email of the fixed user (default equipo@rio360.com.ar)
//   SEONAUT_FIXED_USER_LANG   UI language when the user is created (default es)

import (
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/stjudewashere/seonaut/internal/models"
)

// unusablePassword is not a valid bcrypt hash, so bcrypt.CompareHashAndPassword
// always fails and nobody can sign in with a password.
const unusablePassword = "!noauth"

var noAuthCreateMu sync.Mutex

type noAuthSignupRepository interface {
	UserSignup(email, password, lang, theme string) (*models.User, error)
}

func fixedUserEmail() string {
	if e := os.Getenv("SEONAUT_FIXED_USER_EMAIL"); e != "" {
		return e
	}
	return "equipo@rio360.com.ar"
}

// fixedUser returns the fixed team user, creating it if it does not exist.
func (s *CookieSession) fixedUser() (*models.User, error) {
	email := fixedUserEmail()
	if u, err := s.repository.FindUserByEmail(email); err == nil {
		return u, nil
	}

	noAuthCreateMu.Lock()
	defer noAuthCreateMu.Unlock()
	if u, err := s.repository.FindUserByEmail(email); err == nil {
		return u, nil
	}

	repo, ok := s.repository.(noAuthSignupRepository)
	if !ok {
		return nil, ErrUnexistingUser
	}
	lang := os.Getenv("SEONAUT_FIXED_USER_LANG")
	if lang == "" {
		lang = "es"
	}
	log.Printf("noauth: creating fixed user %s", email)
	return repo.UserSignup(email, unusablePassword, lang, LightTheme)
}

// noAuth replaces the cookie-based authentication: it puts the fixed user in
// the request context and calls the handler.
func (s *CookieSession) noAuth(f func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.fixedUser()
		if err != nil {
			log.Printf("noauth: fixed user: %v", err)
			http.Error(w, "fixed user not available", http.StatusInternalServerError)
			return
		}
		f(w, r.WithContext(s.setUser(user, r.Context())))
	}
}

// NoAuthRedirects sends the login-related pages to "/" before they reach the router.
func NoAuthRedirects(next http.Handler) http.Handler {
	blocked := map[string]bool{
		"/signin":           true,
		"/signup":           true,
		"/signout":          true,
		"/account/password": true,
		"/account/delete":   true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if blocked[r.URL.Path] {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
