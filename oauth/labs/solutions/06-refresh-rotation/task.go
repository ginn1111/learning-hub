package lab

import "sync"

// IDs stand for synthetic lookup keys. Never use these numbers as credentials.
type Family struct {
	mu      sync.Mutex
	Client  string
	Current int
	Expires int64
	Spent   map[int]bool
	Revoked bool
}

// Rotate returns the new internal ID, or zero on rejection.
func (f *Family) Rotate(client string, id int, now int64) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Revoked || now >= f.Expires || client == "" || client != f.Client || id <= 0 {
		return 0
	}
	if f.Spent[id] {
		f.Revoked = true
		return 0
	}
	if id != f.Current {
		return 0
	}
	if f.Spent == nil {
		f.Spent = make(map[int]bool)
	}
	f.Spent[id] = true
	f.Current++
	return f.Current
}
