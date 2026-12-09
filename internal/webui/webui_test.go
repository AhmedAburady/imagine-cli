package webui

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func startTest(t *testing.T) *Server {
	t.Helper()
	t.Setenv(EnvPort, "")
	t.Setenv(EnvDevURL, "")
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "api "+r.URL.Path)
	})
	s, err := Start(api)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func get(t *testing.T, s *Server, path, host, auth string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, s.origin+path, nil)
	if host != "" {
		req.Host = host
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(body)
}

func TestServer(t *testing.T) {
	s := startTest(t)
	bearer := "Bearer " + s.token

	// Client routes get the SPA shell; files are served as they are.
	if code, body := get(t, s, "/mask", "", ""); code != 200 || !strings.Contains(body, "<html") {
		t.Errorf("/mask: %d, want the shell", code)
	}
	// /api needs the token.
	if code, _ := get(t, s, "/api/mask/session", "", ""); code != http.StatusUnauthorized {
		t.Errorf("no token: %d, want 401", code)
	}
	if code, _ := get(t, s, "/api/mask/session", "", "Bearer wrong"); code != http.StatusUnauthorized {
		t.Errorf("wrong token: %d, want 401", code)
	}
	if code, body := get(t, s, "/api/mask/session", "", bearer); code != 200 || body != "api /mask/session" {
		t.Errorf("with token: %d %q", code, body)
	}
	// A rebound host name is refused, token or not.
	if code, _ := get(t, s, "/api/mask/session", "evil.example:80", bearer); code != http.StatusForbidden {
		t.Errorf("foreign Host: %d, want 403", code)
	}
	if code, _ := get(t, s, "/mask", "evil.example", ""); code != http.StatusForbidden {
		t.Errorf("foreign Host on a page: %d, want 403", code)
	}
	// The token travels in the fragment, never in the path or query.
	if u := s.URL("/mask"); !strings.Contains(u, "/mask#token=") {
		t.Errorf("URL %s should carry the token in the fragment", u)
	}
}
