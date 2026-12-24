package lab

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDocuments(t *testing.T) {
	b, err := os.ReadFile("fixtures/grants.json")
	if err != nil {
		t.Fatal(err)
	}
	var grants map[string]Grant
	if err = json.Unmarshal(b, &grants); err != nil {
		t.Fatal(err)
	}
	h := Documents(func(k string) (Grant, bool) { g, ok := grants[k]; return g, ok }, 100)
	const bad = `Bearer error="invalid_request"`
	const invalid = `Bearer error="invalid_token"`
	const scope = `Bearer error="insufficient_scope", scope="documents:read"`
	for _, tc := range []struct {
		name, header string
		code         int
		challenge    string
	}{
		{"valid", "Bearer good", 200, ""},
		{"scheme", "bearer  good", 200, ""},
		{"missing", "", 401, "Bearer"},
		{"other scheme", "Basic good", 401, "Bearer"},
		{"unknown", "Bearer absent", 401, invalid},
		{"wrong audience", "Bearer other", 401, invalid},
		{"expiry", "Bearer old", 401, invalid},
		{"revoked", "Bearer gone", 401, invalid},
		{"wrong scope", "Bearer write", 403, scope},
		{"substring", "Bearer prefix", 403, scope},
		{"malformed", "Bearer good extra", 400, bad},
		{"missing token", "Bearer", 400, bad},
		{"duplicate", "Bearer good", 400, bad},
		{"query", "Bearer good", 400, bad},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/documents", nil)
			if tc.header != "" {
				r.Header.Add("Authorization", tc.header)
			}
			if tc.name == "duplicate" {
				r.Header.Add("Authorization", tc.header)
			}
			if tc.name == "query" {
				r.URL.RawQuery = "access_token=good"
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			got := w.Header().Get("WWW-Authenticate")
			t.Logf("expected %d %q, got %d %q", tc.code, tc.challenge, w.Code, got)
			if w.Code != tc.code || got != tc.challenge {
				t.Fail()
			}
			if tc.code == 200 {
				var result struct{ Documents []string }
				if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") || json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Documents) != 1 || result.Documents[0] != "doc-42" {
					t.Error("expected JSON containing doc-42, got incorrect content or type")
				}
			} else if strings.Contains(w.Body.String(), "doc-42") {
				t.Error("expected no document, got private data")
			}
		})
	}
}
