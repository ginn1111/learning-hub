package lab

import "net/http"

// Session is supplied by trusted server-side code for this exact transaction.
type Session struct {
	LoggedIn bool
	Decision string
}

// Stage handles an offline request. No redirects, codes, or tokens.
func Stage(w http.ResponseWriter, r *http.Request, clients map[string]string, session Session) {
	// TODO: check method, registered callback and allowed request before session.
	http.Error(w, "starter", http.StatusNotImplemented)
}
