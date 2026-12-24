package lab

import (
	"net/http"
	"slices"
	"strings"
)

// Grant is the result of a lookup by the resource server.
type Grant struct {
	Audience, Scope string
	Expires         int64
	Revoked         bool
}

func Documents(lookup func(string) (Grant, bool), now int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deny := func(status int, challenge string) {
			w.Header().Set("WWW-Authenticate", challenge)
			w.WriteHeader(status)
		}
		headers := r.Header.Values("Authorization")
		if len(headers) > 1 || r.URL.Query().Has("access_token") {
			deny(400, `Bearer error="invalid_request"`)
			return
		}
		scheme, raw, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") {
			deny(401, "Bearer")
			return
		}
		token := strings.TrimLeft(raw, " ")
		if token == "" || strings.ContainsAny(token, " \t,") {
			deny(400, `Bearer error="invalid_request"`)
			return
		}
		g, ok := lookup(token)
		if !ok || g.Revoked || now >= g.Expires || g.Audience != "documents" {
			deny(401, `Bearer error="invalid_token"`)
			return
		}
		if !slices.Contains(strings.Split(g.Scope, " "), "documents:read") {
			deny(403, `Bearer error="insufficient_scope", scope="documents:read"`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"documents":["doc-42"]}`))
	})
}
