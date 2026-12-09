// Package maskeditor runs the browser side of `imagine -i image.png --mask`:
// the /mask page of the web UI paints one or more masks over the image, each
// with its prompt, and posts them here. The CLI then runs the edit and hands
// the results back, which the page shows. From there the page can start
// another round, on a result or on the original image: each round is one
// Wait, one run and one Finish, until the page closes the session or goes
// away.
//
// This file holds the session and its lifecycle; handlers.go its HTTP API.
package maskeditor

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/internal/webui"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// Why Wait returned without an edit.
var (
	ErrCancelled = errors.New("mask edit cancelled in the browser")
	ErrClosed    = errors.New("mask editor closed in the browser")
	ErrGone      = errors.New("the mask editor page went away")
)

// Why the page's request was refused.
var (
	errAlreadySent = errors.New("this edit was already sent")
	errNotFinished = errors.New("the round is not finished")
	errMovedOn     = errors.New("the session moved on")
)

const (
	maxRegions    = 8
	maxUploadSize = 256 << 20 // a 4.2 MP PNG base plus its masks, with room
	maxMemory     = 32 << 20  // of an upload, held in memory; the rest spills to disk
	maxJSONSize   = 4 << 10

	// The page checks in every few seconds, but a browser slows the timers
	// of a hidden tab to about once a minute; this long without a request
	// means the tab is gone.
	pageTimeout = 90 * time.Second
	// A page that is unloading says so; unless it comes back within this
	// (a reload does), it is gone.
	leaveGrace = 5 * time.Second
)

// Config describes one editing session. It does not change once the
// session starts.
type Config struct {
	Image    images.Reference // the -i image, as given: round 1 edits it
	Prompt   string           // -p, prefilled into the first region
	Spec     *providers.MaskSpec
	Provider string // gemini or vertex
}

// state is where the current round stands, as the page sees it.
type state string

const (
	stateEditing   state = "editing"   // the page is painting
	stateRunning   state = "running"   // the CLI is running the edit
	stateReady     state = "ready"     // the round's files are saved
	stateFailed    state = "failed"    // the round's run failed
	stateCancelled state = "cancelled" // cancelled before anything was sent
	stateClosed    state = "closed"    // the page closed the session
)

// finished reports whether another round can follow this state.
func (st state) finished() bool { return st == stateReady || st == stateFailed }

// Source is what a round edits.
type Source string

const (
	SourceResult   Source = "result"   // a file the last round saved
	SourceOriginal Source = "original" // Config.Image, the image the session opened on
	SourceSame     Source = "same"     // this round's image, after a failure
)

// Session is one open editor page.
type Session struct {
	cfg    Config
	server *webui.Server

	submitted  chan *providers.MaskedEdit
	cancelled  chan struct{}
	closed     chan struct{}
	cancelOnce sync.Once
	closeOnce  sync.Once

	mu       sync.Mutex
	state    state
	errText  string
	round    int              // 1 for the first round, +1 per round after it
	source   Source           // what this round edits
	current  images.Reference // the image this round edits
	prompts  []string         // the regions' prompts of the edit sent last
	results  []string         // absolute paths of the files the round saved
	lastSeen time.Time
	leaving  time.Time // when the page said it was unloading
}

// Start opens the session's server; URL is the page to show.
func Start(cfg Config) (*Session, error) {
	s := newSession(cfg)
	server, err := webui.Start(s.routes())
	if err != nil {
		return nil, err
	}
	s.server = server
	return s, nil
}

func newSession(cfg Config) *Session {
	return &Session{
		cfg:       cfg,
		submitted: make(chan *providers.MaskedEdit, 1),
		cancelled: make(chan struct{}),
		closed:    make(chan struct{}),
		state:     stateEditing,
		round:     1,
		source:    SourceOriginal,
		current:   cfg.Image,
	}
}

// URL is the editor page, token included.
func (s *Session) URL() string { return s.server.URL("/mask") }

// Round is the number of the round Wait returned last (1, 2, ...).
func (s *Session) Round() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.round
}

// Source is what the round Wait returned last edits.
func (s *Session) Source() Source {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.source
}

// Wait blocks until the page submits an edit, cancels, closes the session,
// goes away, or ctx ends.
func (s *Session) Wait(ctx context.Context) (*providers.MaskedEdit, error) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case edit := <-s.submitted:
			return edit, nil
		case <-s.cancelled:
			return nil, ErrCancelled
		case <-s.closed:
			return nil, ErrClosed
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-tick.C:
			if s.gone() {
				return nil, ErrGone
			}
		}
	}
}

// WhileOpen returns ctx for one round's run, cancelled once the page goes
// away (cause ErrGone) or closes the session (ErrClosed): closing the tab
// mid-edit stops the calls still to come instead of paying for them. Call
// stop when the run ends.
func (s *Session) WhileOpen(ctx context.Context) (_ context.Context, stop func()) {
	ctx, cancel := context.WithCancelCause(ctx)
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.closed:
				cancel(ErrClosed)
				return
			case <-tick.C:
				if s.gone() {
					cancel(ErrGone)
					return
				}
			}
		}
	}()
	return ctx, func() { cancel(context.Canceled) }
}

// gone reports whether the page, once seen, said it was leaving and did not
// come back within leaveGrace, or has been quiet for pageTimeout.
func (s *Session) gone() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lastSeen.IsZero() {
		return false
	}
	if !s.leaving.IsZero() && !s.lastSeen.After(s.leaving) && time.Since(s.leaving) > leaveGrace {
		return true
	}
	return time.Since(s.lastSeen) > pageTimeout
}

// Finish reports the round's run to the page: the saved files, or what went
// wrong.
func (s *Session) Finish(paths []string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = paths
	s.state = stateReady
	if err != nil {
		s.state, s.errText = stateFailed, err.Error()
	}
}

// Close stops the server.
func (s *Session) Close() error { return s.server.Close() }

// seen records a request from the page.
func (s *Session) seen() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastSeen = time.Now()
}

// leave records that the page is unloading.
func (s *Session) leave() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leaving = s.lastSeen
}

// cancel ends a session that has sent nothing yet.
func (s *Session) cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == stateEditing {
		s.state = stateCancelled
		s.cancelOnce.Do(func() { close(s.cancelled) })
	}
}

// closeSession ends the session at the page's request.
func (s *Session) closeSession() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = stateClosed
	s.closeOnce.Do(func() { close(s.closed) })
}

// submit hands an edit to Wait if the round is still editing, and says why
// not otherwise.
func (s *Session) submit(ctx context.Context, edit *providers.MaskedEdit) error {
	s.mu.Lock()
	if s.state != stateEditing {
		s.mu.Unlock()
		return errAlreadySent
	}
	s.state = stateRunning
	s.prompts = make([]string, 0, len(edit.Regions))
	for _, r := range edit.Regions {
		s.prompts = append(s.prompts, r.Prompt)
	}
	s.mu.Unlock()
	// Wait takes it; if the CLI stopped waiting, the page hears why.
	select {
	case s.submitted <- edit:
		return nil
	case <-s.closed:
		return ErrClosed
	case <-s.cancelled:
		return ErrCancelled
	case <-ctx.Done():
		return ctx.Err()
	}
}

// snapshot is the session as the page reads it at one moment. Its slices
// are never changed in place, only replaced, so they are safe to share.
type snapshot struct {
	state   state
	errText string
	round   int
	image   images.Reference
	prompts []string
	results []string
}

func (s *Session) snapshot() snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return snapshot{s.state, s.errText, s.round, s.current, s.prompts, s.results}
}

// nextRound starts the round after `round` on image, if `round` is still
// the latest and finished. The caller loads image first, outside the lock,
// so the page's other requests keep flowing.
func (s *Session) nextRound(round int, source Source, image images.Reference) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.round != round || !s.state.finished() {
		return errMovedOn
	}
	s.current = image
	s.source = source
	s.state, s.errText, s.prompts, s.results = stateEditing, "", nil, nil
	s.round++
	return nil
}
