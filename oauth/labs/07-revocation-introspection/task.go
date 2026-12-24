package lab

import (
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
	// TODO: implement both operations in memory.
	w.WriteHeader(http.StatusNotImplemented)
}
