package lab

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestAuthorize(t *testing.T) {
	data, err := os.ReadFile("fixtures/clients.json")
	if err != nil {
		t.Fatal(err)
	}
	var clients map[string]string
	if err = json.Unmarshal(data, &clients); err != nil {
		t.Fatal(err)
	}
	q := url.Values{"client_id": {"demo"}, "redirect_uri": {clients["demo"]}, "response_type": {"code"}, "scope": {"documents:read"}}
	check := func(name, method, query string, s Session, status int, body string) {
		t.Helper()
		req := httptest.NewRequest(method, "/authorize?"+query, nil)
		w := httptest.NewRecorder()
		Stage(w, req, clients, s)
		got := strings.TrimSpace(w.Body.String())
		if w.Code != status || got != body || w.Header().Get("Location") != "" || status == 405 && w.Header().Get("Allow") != "GET" {
			t.Errorf("%s expected %d %q, no Location and Allow GET on 405, got %d %q Location=%q Allow=%q", name, status, body, w.Code, got, w.Header().Get("Location"), w.Header().Get("Allow"))
		} else {
			t.Logf("%s expected %d %q, got %d %q", name, status, body, w.Code, got)
		}
	}
	yes := Session{true, "allow"}
	check("method", "POST", q.Encode(), yes, 405, "method")
	check("login", "GET", q.Encode()+"&logged_in=true&decision=allow", Session{}, 200, "login")
	check("consent", "GET", q.Encode()+"&decision=allow", Session{true, ""}, 200, "consent")
	check("deny", "GET", q.Encode(), Session{true, "deny"}, 403, "denied")
	check("unknown decision", "GET", q.Encode(), Session{true, "maybe"}, 403, "denied")
	check("approved", "GET", q.Encode(), yes, 200, "ready")
	check("bad escaping", "GET", q.Encode()+"&x=%zz", yes, 400, "invalid_request")
	for key, v := range q {
		check("duplicate "+key, "GET", q.Encode()+"&"+key+"="+url.QueryEscape(v[0]), yes, 400, "invalid_request")
	}
	for _, tc := range [][2]string{{"redirect_uri", clients["demo"] + "/extra"}, {"redirect_uri", clients["other"]}, {"redirect_uri", "http://LOCALHOST:8082/callback"}, {"redirect_uri", ""}, {"client_id", "unknown"}, {"response_type", "token"}, {"scope", "documents:write"}} {
		k, v := tc[0], tc[1]
		prev := q.Get(k)
		q.Set(k, v)
		check(k+" "+v, "GET", q.Encode(), Session{}, 400, "invalid_request")
		q.Set(k, prev)
	}
	q.Set("client_id", "other")
	q.Set("redirect_uri", clients["other"])
	check("second registered client", "GET", q.Encode(), yes, 200, "ready")
}
