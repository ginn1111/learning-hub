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
	// TODO: implement the state changes in README.md.
	return 0
}
