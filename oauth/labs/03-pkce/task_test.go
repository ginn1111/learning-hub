package lab

import (
	"os"
	"strings"
	"testing"
)

func expect(t *testing.T, name string, want, got any) {
	t.Helper()
	if want != got {
		t.Errorf("%s: expected %v, got %v", name, want, got)
	} else {
		t.Logf("%s: expected %v, got %v", name, want, got)
	}
}

func TestState(t *testing.T) {
	expect(t, "match", true, StateOK("txn", "txn"))
	expect(t, "empty", false, StateOK("", ""))
	expect(t, "different", false, StateOK("TXN", "txn"))
	expect(t, "missing", false, StateOK("txn", ""))
}

func vector(t *testing.T) (string, string) {
	b, err := os.ReadFile("fixtures/s256.txt")
	if err != nil {
		t.Fatal(err)
	}
	v := strings.Fields(string(b))
	return v[0], v[1]
}

func TestChallenge(t *testing.T) {
	v, c := vector(t)
	expect(t, "RFC 7636 Appendix B", c, S256(v))
	for _, s := range []string{v[:42], v + "=", strings.Repeat("a", 129), v + "é", v + "\n"} {
		expect(t, "invalid verifier returns empty", true, S256(s) == "")
	}
	expect(t, "128 unreserved characters", "ANCOjIGeodlzy35s3-QtjnTEZKVRcftIGhVl7TKysuU", S256(strings.Repeat("~.-_", 32)))
}

func TestBindings(t *testing.T) {
	v, c := vector(t)
	r := Exchange{"c1", "demo", "http://localhost:8082/callback", v}
	fresh := func() *Grant {
		return &Grant{Code: r.Code, Client: r.Client, Redirect: r.Redirect, Method: "S256", Challenge: c, Expires: 100}
	}
	for _, tc := range []struct {
		name   string
		change func(*Grant, *Exchange)
	}{
		{"code", func(g *Grant, x *Exchange) { x.Code = "c2" }},
		{"client", func(g *Grant, x *Exchange) { x.Client = "other" }},
		{"redirect", func(g *Grant, x *Exchange) { x.Redirect += "/" }},
		{"verifier", func(g *Grant, x *Exchange) { x.Verifier += "x" }},
		{"method", func(g *Grant, x *Exchange) { g.Method = "plain" }},
		{"empty challenge", func(g *Grant, x *Exchange) { g.Challenge = ""; x.Verifier = "" }},
		{"empty client", func(g *Grant, x *Exchange) { g.Client = ""; x.Client = "" }},
		{"empty code", func(g *Grant, x *Exchange) { g.Code = ""; x.Code = "" }},
		{"empty redirect", func(g *Grant, x *Exchange) { g.Redirect = ""; x.Redirect = "" }},
	} {
		g, x := fresh(), r
		tc.change(g, &x)
		expect(t, tc.name, false, g.Redeem(x, 99))
	}
	var missing *Grant
	expect(t, "unknown code", false, missing.Redeem(r, 99))
	expect(t, "expired", false, fresh().Redeem(r, 101))
	expect(t, "expiry boundary", false, fresh().Redeem(r, 100))
	g := fresh()
	bad := r
	bad.Verifier += "x"
	expect(t, "invalid first", false, g.Redeem(bad, 99))
	expect(t, "valid after invalid", true, g.Redeem(r, 99))
	expect(t, "replay", false, g.Redeem(r, 99))
}

func TestConcurrentExchange(t *testing.T) {
	v, c := vector(t)
	g := &Grant{Code: "c1", Client: "demo", Redirect: "http://localhost:8082/callback", Method: "S256", Challenge: c, Expires: 100}
	r := Exchange{g.Code, g.Client, g.Redirect, v}
	start := make(chan struct{})
	results := make(chan bool, 32)
	for range 32 {
		go func() { <-start; results <- g.Redeem(r, 99) }()
	}
	close(start)
	n := 0
	for range 32 {
		if <-results {
			n++
		}
	}
	expect(t, "concurrent winners", 1, n)
}
