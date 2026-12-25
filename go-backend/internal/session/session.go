package session

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

const CookieName = "smart_umrah_session"

type Session struct {
	ID        string
	UserID    int64
	Data      map[string]any
	ExpiresAt time.Time
	mu        sync.Mutex
	isNew     bool
}

func (s *Session) GetString(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.Data[key]
	if !ok || v == nil {
		return ""
	}
	str, _ := v.(string)
	return str
}

func (s *Session) GetInt64(key string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.Data[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return 0
	}
}

func (s *Session) GetBool(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.Data[key]
	if !ok || v == nil {
		return false
	}
	b, _ := v.(bool)
	return b
}

func (s *Session) GetStringMap(key string) map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := map[string]string{}
	v, ok := s.Data[key]
	if !ok || v == nil {
		return res
	}
	if m, ok := v.(map[string]any); ok {
		for k, val := range m {
			if str, ok := val.(string); ok {
				res[k] = str
			}
		}
	} else if m, ok := v.(map[string]string); ok {
		for k, val := range m {
			res[k] = val
		}
	}
	return res
}

func (s *Session) Set(key string, val any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Data == nil {
		s.Data = map[string]any{}
	}
	s.Data[key] = val
}

func (s *Session) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Data, key)
}

func (s *Session) SetFlash(key, val string) {
	s.Set("flash_"+key, val)
}

func (s *Session) PopFlash(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	fk := "flash_" + key
	v, ok := s.Data[fk]
	if !ok || v == nil {
		return ""
	}
	delete(s.Data, fk)
	str, _ := v.(string)
	return str
}

func (s *Session) SetOld(vals map[string]string) {
	s.Set("old_input", vals)
}

func (s *Session) PopOld() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := map[string]string{}
	v, ok := s.Data["old_input"]
	if !ok || v == nil {
		return res
	}
	delete(s.Data, "old_input")
	if m, ok := v.(map[string]any); ok {
		for k, val := range m {
			if str, ok := val.(string); ok {
				res[k] = str
			}
		}
	} else if m, ok := v.(map[string]string); ok {
		for k, val := range m {
			res[k] = val
		}
	}
	return res
}

func (s *Session) CSRFToken() string {
	tok := s.GetString("csrf_token")
	if tok == "" {
		tok = randomHex(24)
		s.Set("csrf_token", tok)
	}
	return tok
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (st *Store) Load(r *http.Request) *Session {
	c, err := r.Cookie(CookieName)
	if err == nil && c.Value != "" {
		var userID sql.NullInt64
		var rawData string
		var exp time.Time
		err = st.db.QueryRow(`SELECT user_id, data, expires_at FROM sessions WHERE id = ?`, c.Value).Scan(&userID, &rawData, &exp)
		if err == nil && time.Now().Before(exp) {
			data := map[string]any{}
			_ = json.Unmarshal([]byte(rawData), &data)
			var uid int64
			if userID.Valid {
				uid = userID.Int64
			}
			return &Session{
				ID:        c.Value,
				UserID:    uid,
				Data:      data,
				ExpiresAt: exp,
			}
		}
	}

	return &Session{
		ID:        randomHex(32),
		Data:      map[string]any{},
		ExpiresAt: time.Now().Add(2 * time.Hour),
		isNew:     true,
	}
}

func (st *Store) Save(w http.ResponseWriter, s *Session) error {
	s.mu.Lock()
	raw, _ := json.Marshal(s.Data)
	userID := sql.NullInt64{Int64: s.UserID, Valid: s.UserID > 0}
	id := s.ID
	exp := s.ExpiresAt
	s.mu.Unlock()

	if time.Now().After(exp) {
		exp = time.Now().Add(2 * time.Hour)
	}

	_, err := st.db.Exec(`
		INSERT INTO sessions (id, user_id, data, expires_at, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(id) DO UPDATE SET
			user_id = excluded.user_id,
			data = excluded.data,
			expires_at = excluded.expires_at,
			updated_at = CURRENT_TIMESTAMP`,
		id, userID, string(raw), exp.UTC().Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    id,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (st *Store) Regenerate(w http.ResponseWriter, s *Session, remember bool) error {
	oldID := s.ID
	_, _ = st.db.Exec(`DELETE FROM sessions WHERE id = ?`, oldID)
	s.ID = randomHex(32)
	s.Set("csrf_token", randomHex(24))
	if remember {
		s.ExpiresAt = time.Now().Add(30 * 24 * time.Hour)
	} else {
		s.ExpiresAt = time.Now().Add(2 * time.Hour)
	}
	return st.Save(w, s)
}

func (st *Store) Destroy(w http.ResponseWriter, s *Session) error {
	_, _ = st.db.Exec(`DELETE FROM sessions WHERE id = ?`, s.ID)
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
