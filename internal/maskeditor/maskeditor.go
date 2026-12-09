// Package maskeditor runs the browser side of `imagine -i image.png --mask`:
// the /mask page of the web UI paints one or more masks over the image, each
// with its prompt, and posts them here. The CLI then runs the edit and hands
// the results back, which the page shows. From there the page can edit a
// result further or start over on the original: each round is one Wait, one
// run and one Finish, until the page is done or goes away.
package maskeditor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/internal/webui"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// Why Wait returned without an edit.
var (
	ErrCancelled = errors.New("mask edit cancelled in the browser")
	ErrDone      = errors.New("mask editor closed in the browser")
	ErrGone      = errors.New("the mask editor page went away")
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

// Config describes one editing session.
type Config struct {
	Image    images.Reference // the -i image, as given
	Prompt   string           // -p, prefilled into the first region
	Spec     *providers.MaskSpec
	Provider string // gemini or vertex
}

// Session is one open editor page.
type Session struct {
	cfg    Config
	server *webui.Server

	submitted chan *providers.MaskedEdit
	cancelled chan struct{}
	closed    chan struct{}
	once      sync.Once
	closeOnce sync.Once

	mu       sync.Mutex
	state    string // editing, running, done, failed, cancelled, closed
	errText  string
	prompts  []string // the regions' prompts of the edit sent last
	results  []string // absolute paths of the saved files
	round    int      // 1 for the first edit, +1 per round after it
	source   Source   // what this round edits
	original images.Reference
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
		state:     "editing",
		round:     1,
		source:    SourceOriginal,
		original:  cfg.Image,
	}
}

// Source is what a round edits.
type Source string

const (
	SourceResult   Source = "result"   // a file the last round saved
	SourceOriginal Source = "original" // the image the session opened on
	SourceSame     Source = "same"     // this round's image, after a failure
)

// URL is the editor page, token included.
func (s *Session) URL() string { return s.server.URL("/mask") }

// Round is the number of the edit Wait returned last (1, 2, ...).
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

// Wait blocks until the page submits an edit, cancels, says it is done,
// goes quiet for pageTimeout once it has been seen, or ctx ends.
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
			return nil, ErrDone
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-tick.C:
			if s.gone() {
				return nil, ErrGone
			}
		}
	}
}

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

// Finish reports the run to the page: the saved files, or what went wrong.
func (s *Session) Finish(paths []string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = paths
	s.state = "done"
	if err != nil {
		s.state, s.errText = "failed", err.Error()
	}
}

// Close stops the server.
func (s *Session) Close() error { return s.server.Close() }

func (s *Session) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /mask/again", s.handleAgain)
	mux.HandleFunc("GET /mask/session", s.handleSession)
	mux.HandleFunc("GET /mask/image", s.handleImage)
	mux.HandleFunc("POST /mask/submit", s.handleSubmit)
	mux.HandleFunc("POST /mask/cancel", s.handleCancel)
	mux.HandleFunc("GET /mask/status", s.handleStatus)
	mux.HandleFunc("GET /mask/result/{i}", s.handleResult)
	mux.HandleFunc("POST /mask/close", s.handleClose)
	mux.HandleFunc("POST /mask/leave", s.handleLeave)
	// Every request counts as the page checking in.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.lastSeen = time.Now()
		s.mu.Unlock()
		mux.ServeHTTP(w, r)
	})
}

type sessionInfo struct {
	Round      int    `json:"round"`
	Name       string `json:"name"`
	Prompt     string `json:"prompt"`
	Model      string `json:"model"`
	ModelName  string `json:"modelName"`
	Provider   string `json:"provider"`
	MinTiles   int    `json:"minTiles"`
	MaxTiles   int    `json:"maxTiles"`
	MaxRatio   int    `json:"maxRatio"`
	MaxRegions int    `json:"maxRegions"`
}

func (s *Session) handleSession(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	image, round := s.cfg.Image, s.round
	s.mu.Unlock()
	prompt := s.cfg.Prompt
	if round > 1 {
		prompt = "" // -p was for the first edit
	}
	writeJSON(w, http.StatusOK, sessionInfo{
		Round:      round,
		Name:       filepath.Base(image.Path),
		Prompt:     prompt,
		Model:      s.cfg.Spec.Model,
		ModelName:  s.cfg.Spec.ModelName,
		Provider:   s.cfg.Provider,
		MinTiles:   s.cfg.Spec.MinTiles,
		MaxTiles:   s.cfg.Spec.MaxTiles,
		MaxRatio:   s.cfg.Spec.MaxRatio,
		MaxRegions: maxRegions,
	})
}

func (s *Session) handleImage(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	image := s.cfg.Image
	s.mu.Unlock()
	w.Header().Set("Content-Type", image.MimeType)
	_, _ = w.Write(image.Data)
}

// handleAgain starts another round: on a result of the last one
// ({"from":"result","index":i}), on the original image ({"from":"original"})
// or, after a failure, on the same image ({"from":"same"}).
func (s *Session) handleAgain(w http.ResponseWriter, r *http.Request) {
	var body struct {
		From  Source `json:"from"`
		Index int    `json:"index"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONSize)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("read the request: %w", err))
		return
	}
	s.mu.Lock()
	round, finished := s.round, s.state == "done" || s.state == "failed"
	results := s.results
	s.mu.Unlock()
	if !finished {
		writeError(w, http.StatusConflict, errors.New("the edit is not finished"))
		return
	}

	var next images.Reference
	switch body.From {
	case SourceResult:
		if body.Index < 0 || body.Index >= len(results) {
			writeError(w, http.StatusBadRequest, fmt.Errorf("no result %d", body.Index))
			return
		}
		// Read outside the lock: the page's other requests keep flowing.
		path := results[body.Index]
		loaded, err := images.Load(path)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Errorf("read %s: %w", path, err))
			return
		}
		if len(loaded) != 1 {
			writeError(w, http.StatusInternalServerError, fmt.Errorf("read %s: found %d images, want 1", path, len(loaded)))
			return
		}
		next = loaded[0]
	case SourceOriginal:
		next = s.original
	case SourceSame:
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown source %q", body.From))
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.round != round || (s.state != "done" && s.state != "failed") {
		writeError(w, http.StatusConflict, errors.New("the session moved on"))
		return
	}
	if body.From != SourceSame {
		s.cfg.Image = next
	}
	s.source = body.From
	s.state, s.errText, s.prompts, s.results = "editing", "", nil, nil
	s.round++
	w.WriteHeader(http.StatusNoContent)
}

// handleSubmit takes the base the page exported (drawn upright, at the size
// the edit runs at) and each region's mask and prompt, as multipart fields
// base, mask0..maskN and prompt0..promptN, and checks them as a mask file
// would be checked.
func (s *Session) handleSubmit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxMemory); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("read the edit: %w", err))
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	base, err := formFile(r, "base")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.cfg.Spec.CheckBase(base); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("image: %w", err))
		return
	}
	edit := &providers.MaskedEdit{Base: base}
	for i := 0; ; i++ {
		key := strconv.Itoa(i)
		if _, ok := r.MultipartForm.File["mask"+key]; !ok {
			break
		}
		if i == maxRegions {
			writeError(w, http.StatusBadRequest, fmt.Errorf("at most %d regions", maxRegions))
			return
		}
		mask, err := formFile(r, "mask"+key)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if err := s.cfg.Spec.CheckMask(base, mask); err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("region %d: %w", i+1, err))
			return
		}
		prompt := r.FormValue("prompt" + key)
		if prompt == "" {
			writeError(w, http.StatusBadRequest, fmt.Errorf("region %d has no prompt", i+1))
			return
		}
		edit.Regions = append(edit.Regions, providers.MaskRegion{Mask: mask, Prompt: prompt})
	}
	if len(edit.Regions) == 0 {
		writeError(w, http.StatusBadRequest, errors.New("paint at least one region"))
		return
	}

	s.mu.Lock()
	if s.state != "editing" {
		s.mu.Unlock()
		writeError(w, http.StatusConflict, errors.New("this edit was already sent"))
		return
	}
	s.state = "running"
	s.prompts = nil
	for _, rg := range edit.Regions {
		s.prompts = append(s.prompts, rg.Prompt)
	}
	s.mu.Unlock()
	// Wait takes it; if the CLI stopped waiting, the page hears why.
	select {
	case s.submitted <- edit:
		writeJSON(w, http.StatusAccepted, map[string]int{"regions": len(edit.Regions)})
	case <-s.closed:
		writeError(w, http.StatusGone, ErrDone)
	case <-s.cancelled:
		writeError(w, http.StatusGone, ErrCancelled)
	case <-r.Context().Done():
	}
}

func (s *Session) handleCancel(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	if s.state == "editing" {
		s.state = "cancelled"
		s.once.Do(func() { close(s.cancelled) })
	}
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

type status struct {
	State   string   `json:"state"`
	Error   string   `json:"error,omitempty"`
	Prompts []string `json:"prompts,omitempty"` // of the edit sent last, for a reloaded page
	Results []result `json:"results,omitempty"`
}

type result struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Folder string `json:"folder"` // for display, home as ~
	URL    string `json:"url"`
}

func (s *Session) handleStatus(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	st := status{State: s.state, Error: s.errText, Prompts: s.prompts}
	for i, p := range s.results {
		st.Results = append(st.Results, result{Name: filepath.Base(p), Path: p, Folder: displayDir(p), URL: fmt.Sprintf("/mask/result/%d", i)})
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, st)
}

func (s *Session) handleResult(w http.ResponseWriter, r *http.Request) {
	i, err := strconv.Atoi(r.PathValue("i"))
	s.mu.Lock()
	ok := err == nil && i >= 0 && i < len(s.results)
	var p string
	if ok {
		p = s.results[i]
	}
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(data))
	_, _ = w.Write(data)
}

func (s *Session) handleClose(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	s.state = "closed"
	s.mu.Unlock()
	s.closeOnce.Do(func() { close(s.closed) })
	w.WriteHeader(http.StatusNoContent)
}

// handleLeave is the page unloading: a closed tab, or a reload that comes
// straight back.
func (s *Session) handleLeave(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	s.leaving = s.lastSeen
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// displayDir is p's folder with the home folder shown as ~.
func displayDir(p string) string {
	dir := filepath.Dir(p)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if rel, err := filepath.Rel(home, dir); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return filepath.Join("~", rel)
		}
	}
	return dir
}

func formFile(r *http.Request, field string) (images.Reference, error) {
	f, _, err := r.FormFile(field)
	if err != nil {
		return images.Reference{}, fmt.Errorf("missing %s", field)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(f)
	if err != nil {
		return images.Reference{}, fmt.Errorf("read %s: %w", field, err)
	}
	return images.Reference{MimeType: http.DetectContentType(data), Data: data, Path: field + ".png"}, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}
