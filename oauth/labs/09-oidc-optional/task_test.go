package lab

import (
	"encoding/json"
	"os"
	"testing"
)

func TestClaims(t *testing.T) {
	b, err := os.ReadFile("fixtures/login.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Login  Login
		Claims VerifiedClaims
	}
	if err = json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	check := func(name string, want bool, change func(*VerifiedClaims, *Login)) {
		c, l := f.Claims, f.Login
		change(&c, &l)
		got := Accept(c, l)
		t.Logf("%s expected %t, got %t", name, want, got)
		if want != got {
			t.Fail()
		}
	}
	check("valid", true, func(*VerifiedClaims, *Login) {})
	check("another login", true, func(c *VerifiedClaims, l *Login) {
		c.Azp = "app"
		l.ClientID = "app"
		c.Aud = []string{"app"}
		c.Nonce = "tx-b"
		l.Nonce = c.Nonce
		c.Iat = l.Now
		c.Exp = l.Now + 1
	})
	check("issuer suffix", false, func(c *VerifiedClaims, l *Login) { c.Iss += "/" })
	check("empty issuer", false, func(c *VerifiedClaims, l *Login) { c.Iss = ""; l.Issuer = "" })
	check("empty subject", false, func(c *VerifiedClaims, l *Login) { c.Sub = "" })
	check("API audience", false, func(c *VerifiedClaims, l *Login) { c.Aud = []string{"documents"} })
	check("empty client", false, func(c *VerifiedClaims, l *Login) { c.Aud = []string{""}; l.ClientID = "" })
	check("missing audience", false, func(c *VerifiedClaims, l *Login) { c.Aud = nil })
	check("extra audience", false, func(c *VerifiedClaims, l *Login) { c.Aud = []string{"demo", "other"} })
	check("wrong authorized party", false, func(c *VerifiedClaims, l *Login) { c.Azp = "other" })
	check("different transaction", false, func(c *VerifiedClaims, l *Login) { c.Nonce = "tx-b" })
	check("no nonce", false, func(c *VerifiedClaims, l *Login) { l.Nonce = ""; c.Nonce = "" })
	check("missing issue time", false, func(c *VerifiedClaims, l *Login) { c.Iat = 0 })
	check("future issue time", false, func(c *VerifiedClaims, l *Login) { c.Iat = l.Now + 1 })
	check("exact expiry", false, func(c *VerifiedClaims, l *Login) { c.Exp = l.Now })
	check("expired", false, func(c *VerifiedClaims, l *Login) { c.Exp = l.Now - 1 })
}
