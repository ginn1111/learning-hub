package lab

import "sync/atomic"

// Grant is one immutable authorization record plus an atomic use flag.
// Always share it by pointer.
type Grant struct {
	Code, Client, Redirect, Method, Challenge string
	Expires                                   int64
	used                                      atomic.Bool
}

type Exchange struct {
	Code, Client, Redirect, Verifier string
}

func StateOK(saved, returned string) bool {
	// TODO: check at the demo client's callback.
	return false
}

func S256(verifier string) string {
	// TODO: return "" for malformed input.
	return ""
}

func (g *Grant) Redeem(r Exchange, now int64) bool {
	// TODO: validate all bindings before claiming the record once.
	return false
}
