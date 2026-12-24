package lab

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLifecycle(t *testing.T) {
	raw, err := os.ReadFile("fixtures/tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows map[string]Record
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	s := &Service{Now: 100, Records: map[[32]byte]Record{}, Authenticate: func(r *http.Request) string {
		name, pass, ok := r.BasicAuth()
		if !ok || pass != "fixture" {
			return ""
		}
		return name
	}}
	for id, row := range rows {
		s.Records[sha256.Sum256([]byte(id))] = row
	}
	check := func(method, path, user, body string, status int, want string) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if user != "" {
			r.SetBasicAuth(user, "fixture")
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		got := strings.TrimSpace(w.Body.String())
		if w.Code != status || (status == 200 && got != want) {
			t.Errorf("%s %s %s %s expected %d %s got %d %s", method, path, user, body, status, want, w.Code, got)
		} else {
			t.Logf("%s %s expected %d %s got %d %s", method, path, status, want, w.Code, got)
		}
		if status == 200 && path == "/introspect" && !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Error("expected JSON, got", w.Header().Get("Content-Type"))
		}
	}
	const yes = `{"active":true}`
	const no = `{"active":false}`
	check("POST", "/introspect", "", "token=valid", 401, "")
	check("POST", "/introspect", "demo", "token=valid", 401, "")
	check("POST", "/revoke", "docs", "token=valid", 401, "")
	check("POST", "/revoke", "", "token=valid", 401, "")
	check("GET", "/revoke?token=valid", "demo", "", 405, "")
	check("POST", "/revoke?token=valid", "demo", "", 400, "")
	check("POST", "/revoke", "demo", "token=valid&token=expired", 400, "")
	check("POST", "/introspect", "docs", "token=", 400, "")
	check("POST", "/introspect", "docs", "token=valid", 200, yes)
	for _, id := range []string{"expired", "missing", "hidden"} {
		check("POST", "/introspect", "docs", "token="+id, 200, no)
	}
	for _, id := range []string{"foreign", "missing", "valid", "valid"} {
		check("POST", "/revoke", "demo", "token="+id, 200, "")
	}
	check("POST", "/introspect", "docs", "token=valid", 200, no)
	check("POST", "/introspect", "docs", "token=foreign", 200, yes)
}
