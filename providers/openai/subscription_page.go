package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// signinRoute is the web UI's page for the sign-in (web/src/routes/sign-in.tsx).
const signinRoute = "/sign-in"

// pageWait caps how long the CLI waits for the page to show the sign-in's
// end, so a closed tab can't hang it.
const pageWait = 5 * time.Second

// The page's states, and why a sign-in failed: the page words each reason
// and the terminal prints the details.
const (
	stateFinishing = "finishing"
	stateSignedIn  = "signed-in"
	stateFailed    = "failed"

	reasonState    = "state"
	reasonDenied   = "denied"
	reasonNoCode   = "no-code"
	reasonExchange = "exchange"
	reasonSave     = "save"
)

type signinError struct {
	reason string
	err    error
}

func (e *signinError) Error() string { return e.err.Error() }
func (e *signinError) Unwrap() error { return e.err }

// signinPage is the sign-in as the page sees it, served at /api/signin/status.
type signinPage struct {
	mu     sync.Mutex
	state  string
	reason string
	cause  error

	failed    chan struct{} // closed when the callback fails the sign-in
	shown     chan struct{} // closed once the page has read an end state
	failOnce  sync.Once
	shownOnce sync.Once
}

func newSigninPage() *signinPage {
	return &signinPage{state: stateFinishing, failed: make(chan struct{}), shown: make(chan struct{})}
}

func (p *signinPage) fail(reason string, cause error) {
	p.mu.Lock()
	p.state, p.reason, p.cause = stateFailed, reason, cause
	p.mu.Unlock()
	p.failOnce.Do(func() { close(p.failed) })
}

func (p *signinPage) succeed() {
	p.mu.Lock()
	p.state = stateSignedIn
	p.mu.Unlock()
}

func (p *signinPage) err() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cause
}

// waitShown returns once the page has shown the end state, after pageWait,
// or when ctx ends.
func (p *signinPage) waitShown(ctx context.Context) {
	select {
	case <-p.shown:
	case <-time.After(pageWait):
	case <-ctx.Done():
	}
}

func (p *signinPage) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /signin/status", func(w http.ResponseWriter, _ *http.Request) {
		p.mu.Lock()
		body := map[string]string{"state": p.state}
		if p.reason != "" {
			body["reason"] = p.reason
		}
		ended := p.state != stateFinishing
		p.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
		if ended {
			p.shownOnce.Do(func() { close(p.shown) })
		}
	})
	return mux
}
