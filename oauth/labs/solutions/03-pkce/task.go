package lab

import (
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"sync/atomic"
)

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
	return saved != "" && saved == returned
}

var allowed = regexp.MustCompile("^[A-Za-z0-9._~-]{43,128}$")

func S256(verifier string) string {
	if !allowed.MatchString(verifier) {
		return ""
	}
	digest := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(digest[:])
}

func (g *Grant) Redeem(r Exchange, now int64) bool {
	if g == nil || g.Code == "" || g.Code != r.Code || g.Client == "" || g.Client != r.Client ||
		g.Redirect == "" || g.Redirect != r.Redirect || now >= g.Expires ||
		g.Method != "S256" || g.Challenge == "" || g.Challenge != S256(r.Verifier) {
		return false
	}
	return g.used.CompareAndSwap(false, true)
}
