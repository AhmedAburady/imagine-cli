// Package webui serves imagine's browser UI: the Start app in web/, built in
// SPA mode into dist/ and embedded in the binary. A page is opened for one
// CLI invocation (the --mask editor, say) from a local server that lives
// only as long as that invocation.
//
// The server listens on 127.0.0.1 only. A random token travels in the URL
// fragment, which browsers never send to the server or put in a Referer,
// and the page returns it as a bearer header on every /api call. Requests
// whose Host is not this server are refused, which defeats DNS rebinding.
package webui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strings"
	"time"
)

//go:embed all:dist
var dist embed.FS

// shell is the SPA shell Start prerenders; every client route serves it.
const shell = "_shell.html"

// Environment knobs for working on the web app (see web/AGENTS.md).
const (
	// EnvPort fixes the server's port, so the Vite dev server can proxy /api.
	EnvPort = "IMAGINE_WEB_PORT"
	// EnvDevURL opens this origin (the Vite dev server) instead of the
	// embedded build, and accepts it as a Host.
	EnvDevURL = "IMAGINE_WEB_DEV_URL"
	// EnvNoBrowser, when set, only prints the page's URL: for SSH sessions,
	// coding agents and browser tests.
	EnvNoBrowser = "IMAGINE_NO_BROWSER"
)

// Server is one page's local server.
type Server struct {
	srv    *http.Server
	ln     net.Listener
	token  string
	origin string // what the browser opens
	hosts  []string
}

// Start serves the embedded app and api (mounted at /api/) until Close.
func Start(api http.Handler) (*Server, error) {
	addr := "127.0.0.1:0"
	if port := os.Getenv(EnvPort); port != "" {
		addr = "127.0.0.1:" + port
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("start the local web server: %w", err)
	}
	token, err := newToken()
	if err != nil {
		_ = ln.Close()
		return nil, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	s := &Server{
		ln:     ln,
		token:  token,
		origin: fmt.Sprintf("http://127.0.0.1:%d", port),
		hosts:  []string{fmt.Sprintf("127.0.0.1:%d", port), fmt.Sprintf("localhost:%d", port)},
	}
	if dev := os.Getenv(EnvDevURL); dev != "" {
		s.origin = strings.TrimSuffix(dev, "/")
		s.hosts = append(s.hosts, strings.TrimPrefix(strings.TrimPrefix(s.origin, "http://"), "https://"))
	}

	static, err := fs.Sub(dist, "dist")
	if err != nil {
		_ = ln.Close()
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", s.authorized(http.StripPrefix("/api", api)))
	mux.Handle("/", spa(static))
	s.srv = &http.Server{
		Handler:           s.sameHost(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() { _ = s.srv.Serve(ln) }()
	return s, nil
}

// URL is the page to open for route (such as "/mask"), token included.
func (s *Server) URL(route string) string {
	return s.origin + route + "#token=" + s.token
}

// Close stops the server, letting in-flight requests finish briefly.
func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return s.srv.Shutdown(ctx)
}

// sameHost refuses requests addressed to any other host name: a page on
// another site that rebinds its DNS to 127.0.0.1 still sends its own Host.
func (s *Server) sameHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, h := range s.hosts {
			if strings.EqualFold(r.Host, h) {
				w.Header().Set("Referrer-Policy", "no-referrer")
				w.Header().Set("X-Content-Type-Options", "nosniff")
				w.Header().Set("X-Frame-Options", "DENY")
				next.ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, "unknown host", http.StatusForbidden)
	})
}

// authorized requires the session token as a bearer header.
func (s *Server) authorized(next http.Handler) http.Handler {
	want := []byte("Bearer " + s.token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			http.Error(w, "missing or wrong session token", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// spa serves a file when one exists and the shell for anything else, so
// client routes such as /mask load the app.
func spa(static fs.FS) http.Handler {
	files := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" && name != shell {
			if info, err := fs.Stat(static, name); err == nil && !info.IsDir() {
				if strings.HasPrefix(name, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // hashed names
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		page, err := fs.ReadFile(static, shell)
		if err != nil {
			http.Error(w, "the web UI is not built into this binary", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(page)
	})
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("make a session token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// OpenBrowser opens url in the default browser. It fails where there is no
// browser to open (an SSH session, say); the caller prints the URL anyway.
func OpenBrowser(url string) error {
	if os.Getenv(EnvNoBrowser) != "" {
		return fmt.Errorf("%s is set", EnvNoBrowser)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return errors.New("no display to open a browser on")
		}
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
