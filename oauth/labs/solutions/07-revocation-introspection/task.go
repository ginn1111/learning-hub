package lab

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"sync"
)

type Record struct {
	Owner, Audience string
	Exp             int64
	Revoked         bool
}

type Service struct {
	mu           sync.Mutex
	Now          int64
	Authenticate func(*http.Request) string // verified principal, or empty
	Records      map[[32]byte]Record
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path != "/revoke" && path != "/introspect" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		w.WriteHeader(405)
		return
	}
	caller := s.Authenticate(r)
	if (path == "/revoke" && caller != "demo") || (path == "/introspect" && caller != "docs") {
		w.Header().Set("WWW-Authenticate", `Basic realm="lab"`)
		w.WriteHeader(401)
		return
	}
	if r.ParseForm() != nil || len(r.PostForm["token"]) != 1 || r.PostForm.Get("token") == "" {
		w.WriteHeader(400)
		return
	}
	key := sha256.Sum256([]byte(r.PostForm.Get("token")))
	s.mu.Lock()
	rec, ok := s.Records[key]
	if path == "/revoke" && ok && rec.Owner == caller {
		rec.Revoked = true
		s.Records[key] = rec
	}
	s.mu.Unlock()
	if path == "/revoke" {
		w.WriteHeader(200)
		return
	}
	active := ok && !rec.Revoked && rec.Exp > s.Now && rec.Audience == caller
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"active": active})
}
