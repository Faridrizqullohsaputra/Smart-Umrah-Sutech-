package middleware

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"net/http"
	"strings"

	"smart-umrah-go/internal/models"
	"smart-umrah-go/internal/session"
)

type ctxKey string

const (
	sessionKey ctxKey = "session"
	userKey    ctxKey = "user"
)

func GetSession(r *http.Request) *session.Session {
	s, _ := r.Context().Value(sessionKey).(*session.Session)
	return s
}

func GetUser(r *http.Request) *models.User {
	u, _ := r.Context().Value(userKey).(*models.User)
	return u
}

type Manager struct {
	DB       *sql.DB
	Sessions *session.Store
}

// Wrap applies session loading, _method override, and user loading to all requests.
func (m *Manager) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess := m.Sessions.Load(r)
		// Ensure CSRF token exists
		_ = sess.CSRFToken()

		ctx := context.WithValue(r.Context(), sessionKey, sess)

		if sess.UserID > 0 {
			var u models.User
			err := m.DB.QueryRow(`SELECT id, name, email, password, COALESCE(phone,''), role FROM users WHERE id = ?`, sess.UserID).
				Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.Phone, &u.Role)
			if err == nil {
				ctx = context.WithValue(ctx, userKey, &u)
			} else {
				sess.UserID = 0
			}
		}

		// Method override for HTML forms (POST with _method=PUT/DELETE)
		if r.Method == http.MethodPost {
			ct := r.Header.Get("Content-Type")
			if strings.HasPrefix(ct, "multipart/form-data") {
				_ = r.ParseMultipartForm(10 << 20)
			} else {
				_ = r.ParseForm()
			}
			override := strings.ToUpper(strings.TrimSpace(r.FormValue("_method")))
			if override == http.MethodPut || override == http.MethodDelete || override == http.MethodPatch {
				r.Method = override
			}

			// Verify CSRF token for state-changing browser requests
			reqToken := r.FormValue("_token")
			sessToken := sess.GetString("csrf_token")
			if sessToken != "" && subtle.ConstantTimeCompare([]byte(reqToken), []byte(sessToken)) != 1 {
				http.Error(w, "419 Page Expired (invalid CSRF token)", http.StatusForbidden)
				return
			}
		}

		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

func (m *Manager) RequireGuest(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := GetUser(r)
		if u != nil {
			if u.IsAdmin() {
				http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
			} else {
				http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			}
			return
		}
		next(w, r)
	}
}

func (m *Manager) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if GetUser(r) == nil {
			sess := GetSession(r)
			if r.Method == http.MethodGet && sess != nil {
				sess.Set("intended_url", r.URL.RequestURI())
				_ = m.Sessions.Save(w, sess)
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (m *Manager) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return m.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := GetUser(r)
		if !u.IsAdmin() {
			sess := GetSession(r)
			sess.SetFlash("error", "Anda tidak memiliki akses ke halaman admin.")
			_ = m.Sessions.Save(w, sess)
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			return
		}
		next(w, r)
	})
}

func (m *Manager) RequireJamaah(next http.HandlerFunc) http.HandlerFunc {
	return m.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := GetUser(r)
		if u.IsAdmin() {
			http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
			return
		}
		next(w, r)
	})
}
