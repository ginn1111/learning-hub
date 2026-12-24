package platform

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBaseline(t *testing.T) {
	for _, name := range []string{"Authorization", "Documents", "Client"} {
		s := httptest.NewServer(Router(name))
		defer s.Close()
		for path, want := range map[string]int{"/": 200, "/healthz": 200, "/authorize": 404, "/token": 404, "/documents": 404, "/callback": 404} {
			r, e := s.Client().Get(s.URL + path)
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(r.Body)
			r.Body.Close()
			if e != nil || r.StatusCode != want || path == "/healthz" && string(b) != "ok\n" || path == "/" && !strings.Contains(string(b), name) {
				t.Errorf("%s %s expected %d got %d %q", name, path, want, r.StatusCode, b)
			}
		}
	}
}
