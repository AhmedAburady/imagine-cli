package maskeditor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// routes is the page's API, mounted under /api/ by internal/webui.
func (s *Session) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /mask/session", s.handleSession)
	mux.HandleFunc("GET /mask/image", s.handleImage)
	mux.HandleFunc("POST /mask/submit", s.handleSubmit)
	mux.HandleFunc("GET /mask/status", s.handleStatus)
	mux.HandleFunc("GET /mask/result/{i}", s.handleResult)
	mux.HandleFunc("POST /mask/round", s.handleRound)
	mux.HandleFunc("POST /mask/cancel", s.handleCancel)
	mux.HandleFunc("POST /mask/close", s.handleClose)
	mux.HandleFunc("POST /mask/leave", s.handleLeave)
	// Every request counts as the page checking in.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.seen()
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
	TileSize   int    `json:"tileSize"`
	MinTiles   int    `json:"minTiles"`
	MaxTiles   int    `json:"maxTiles"`
	MaxRatio   int    `json:"maxRatio"`
	MaxRegions int    `json:"maxRegions"`
}

func (s *Session) handleSession(w http.ResponseWriter, _ *http.Request) {
	snap := s.snapshot()
	prompt := s.cfg.Prompt
	if snap.round > 1 {
		prompt = "" // -p was for the first round
	}
	writeJSON(w, http.StatusOK, sessionInfo{
		Round:      snap.round,
		Name:       filepath.Base(snap.image.Path),
		Prompt:     prompt,
		Model:      s.cfg.Spec.Model,
		ModelName:  s.cfg.Spec.ModelName,
		Provider:   s.cfg.Provider,
		TileSize:   providers.TileSize,
		MinTiles:   s.cfg.Spec.MinTiles,
		MaxTiles:   s.cfg.Spec.MaxTiles,
		MaxRatio:   s.cfg.Spec.MaxRatio,
		MaxRegions: maxRegions,
	})
}

func (s *Session) handleImage(w http.ResponseWriter, _ *http.Request) {
	image := s.snapshot().image
	w.Header().Set("Content-Type", image.MimeType)
	_, _ = w.Write(image.Data)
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
	edit, err := s.readEdit(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	switch err := s.submit(r.Context(), edit); {
	case errors.Is(err, errAlreadySent):
		writeError(w, http.StatusConflict, err)
	case errors.Is(err, ErrClosed), errors.Is(err, ErrCancelled):
		writeError(w, http.StatusGone, err)
	case err != nil: // the page went away mid-request
	default:
		writeJSON(w, http.StatusAccepted, map[string]int{"regions": len(edit.Regions)})
	}
}

func (s *Session) readEdit(r *http.Request) (*providers.MaskedEdit, error) {
	base, err := formFile(r, "base")
	if err != nil {
		return nil, err
	}
	if err := s.cfg.Spec.CheckBase(base); err != nil {
		return nil, fmt.Errorf("image: %w", err)
	}
	edit := &providers.MaskedEdit{Base: base}
	for i := 0; ; i++ {
		key := strconv.Itoa(i)
		if _, ok := r.MultipartForm.File["mask"+key]; !ok {
			break
		}
		if i == maxRegions {
			return nil, fmt.Errorf("at most %d regions", maxRegions)
		}
		mask, err := formFile(r, "mask"+key)
		if err != nil {
			return nil, err
		}
		if err := s.cfg.Spec.CheckMask(base, mask); err != nil {
			return nil, fmt.Errorf("region %d: %w", i+1, err)
		}
		prompt := r.FormValue("prompt" + key)
		if prompt == "" {
			return nil, fmt.Errorf("region %d has no prompt", i+1)
		}
		edit.Regions = append(edit.Regions, providers.MaskRegion{Mask: mask, Prompt: prompt})
	}
	if len(edit.Regions) == 0 {
		return nil, errors.New("paint at least one region")
	}
	return edit, nil
}

type status struct {
	State   state    `json:"state"`
	Error   string   `json:"error,omitempty"`
	Prompts []string `json:"prompts,omitempty"` // of the edit sent last, for a reloaded page
	Results []result `json:"results,omitempty"`
}

type result struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Folder string `json:"folder"` // for display, home as ~
	URL    string `json:"url"`    // under the API, like every other route here
}

func (s *Session) handleStatus(w http.ResponseWriter, _ *http.Request) {
	snap := s.snapshot()
	st := status{State: snap.state, Error: snap.errText, Prompts: snap.prompts}
	for i, p := range snap.results {
		st.Results = append(st.Results, result{Name: filepath.Base(p), Path: p, Folder: displayDir(p), URL: fmt.Sprintf("/mask/result/%d", i)})
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Session) handleResult(w http.ResponseWriter, r *http.Request) {
	results := s.snapshot().results
	i, err := strconv.Atoi(r.PathValue("i"))
	if err != nil || i < 0 || i >= len(results) {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile(results[i])
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(data))
	_, _ = w.Write(data)
}

// handleRound starts another round: on a result of the last one
// ({"from":"result","index":i}), on the original image ({"from":"original"})
// or, after a failure, on the same image ({"from":"same"}).
func (s *Session) handleRound(w http.ResponseWriter, r *http.Request) {
	var body struct {
		From  Source `json:"from"`
		Index int    `json:"index"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONSize)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("read the request: %w", err))
		return
	}
	snap := s.snapshot()
	if !snap.state.finished() {
		writeError(w, http.StatusConflict, errNotFinished)
		return
	}
	var image images.Reference
	switch body.From {
	case SourceResult:
		if body.Index < 0 || body.Index >= len(snap.results) {
			writeError(w, http.StatusBadRequest, fmt.Errorf("no result %d", body.Index))
			return
		}
		loaded, err := loadOne(snap.results[body.Index])
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		image = loaded
	case SourceOriginal:
		image = s.cfg.Image
	case SourceSame:
		image = snap.image
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown source %q", body.From))
		return
	}
	if err := s.nextRound(snap.round, body.From, image); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func loadOne(path string) (images.Reference, error) {
	loaded, err := images.Load(path)
	if err != nil {
		return images.Reference{}, fmt.Errorf("read %s: %w", path, err)
	}
	if len(loaded) != 1 {
		return images.Reference{}, fmt.Errorf("read %s: found %d images, want 1", path, len(loaded))
	}
	return loaded[0], nil
}

func (s *Session) handleCancel(w http.ResponseWriter, _ *http.Request) {
	s.cancel()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Session) handleClose(w http.ResponseWriter, _ *http.Request) {
	s.closeSession()
	w.WriteHeader(http.StatusNoContent)
}

// handleLeave is the page unloading: a closed tab, or a reload that comes
// straight back.
func (s *Session) handleLeave(w http.ResponseWriter, _ *http.Request) {
	s.leave()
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
