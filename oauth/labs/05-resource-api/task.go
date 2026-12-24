package lab

import "net/http"

// Grant is the result of a lookup by the resource server.
type Grant struct {
	Audience, Scope string
	Expires         int64
	Revoked         bool
}

func Documents(lookup func(string) (Grant, bool), now int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: enforce the policy before returning any document.
		w.WriteHeader(http.StatusNotImplemented)
	})
}
