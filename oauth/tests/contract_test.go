// These tests target only the local study stack and use synthetic credentials.
package tests

import (
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLocalContract(t *testing.T) {
	step, _ := strconv.Atoi(os.Getenv("LAB_STEP"))
	if step < 2 {
		t.Skip("set LAB_STEP=2 or higher after implementing the matching HTTP routes")
	}
	c := http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	check := func(name string, port string, path string, form url.Values, token string, want int) {
		t.Run(name, func(t *testing.T) {
			method := "GET"
			if form != nil {
				method = "POST"
			}
			req, err := http.NewRequest(method, "http://127.0.0.1:"+port+path, strings.NewReader(form.Encode()))
			if err != nil {
				t.Fatal(err)
			}
			if form != nil {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			resp, err := c.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != want {
				t.Errorf("expected %d got %d", want, resp.StatusCode)
			}
			if resp.Header.Get("Location") != "" {
				t.Error("unexpected redirect")
			}
			if port == "8081" && want == 401 && !strings.HasPrefix(resp.Header.Get("WWW-Authenticate"), "Bearer") {
				t.Error("missing Bearer challenge")
			}
		})
	}
	q := url.Values{"client_id": {"demo"}, "response_type": {"code"}, "scope": {"documents:read"}, "state": {"fictional"}, "code_challenge_method": {"S256"}, "code_challenge": {"E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"}, "redirect_uri": {"http://localhost:8082/callback"}}
	check("login", "8080", "/authorize?"+q.Encode(), nil, "", 200)
	q.Set("redirect_uri", "http://localhost:8082/callback/extra")
	check("reject suffix", "8080", "/authorize?"+q.Encode(), nil, "", 400)
	if step >= 3 {
		check("state mismatch", "8082", "/callback?code=fake&state=unknown", nil, "", 400)
		check("invalid code", "8080", "/token", url.Values{"client_id": {"demo"}, "grant_type": {"authorization_code"}, "redirect_uri": {"http://localhost:8082/callback"}, "code": {"invalid"}, "code_verifier": {strings.Repeat("a", 43)}}, "", 400)
	}
	if step >= 5 {
		check("anonymous", "8081", "/documents", nil, "", 401)
		check("unknown token", "8081", "/documents", nil, "fake", 401)
	}
	if step >= 7 {
		for _, p := range []string{"/introspect", "/revoke"} {
			check("unauthenticated "+p, "8080", p, url.Values{"token": {"invalid"}}, "", 401)
		}
	}
}
