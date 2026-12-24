package lab

import (
	"io"
	"net/http"
	"net/url"
)

// Session is supplied by trusted server-side code for this exact transaction.
type Session struct {
	LoggedIn bool
	Decision string
}

// Stage handles an offline request. No redirects, codes, or tokens.
func Stage(w http.ResponseWriter, r *http.Request, clients map[string]string, session Session) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		w.WriteHeader(http.StatusMethodNotAllowed)
		io.WriteString(w, "method")
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	id := q.Get("client_id")
	registered := clients[id]
	valid := err == nil && id != "" && registered != "" && registered == q.Get("redirect_uri") && q.Get("response_type") == "code" && q.Get("scope") == "documents:read"
	for _, name := range []string{"client_id", "redirect_uri", "response_type", "scope"} {
		if len(q[name]) != 1 {
			valid = false
		}
	}
	switch {
	case !valid:
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, "invalid_request")
	case !session.LoggedIn:
		io.WriteString(w, "login")
	case session.Decision == "":
		io.WriteString(w, "consent")
	case session.Decision == "allow":
		io.WriteString(w, "ready")
	default:
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, "denied")
	}
}
