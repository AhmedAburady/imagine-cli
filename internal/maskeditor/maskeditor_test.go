package maskeditor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

func pngBytes(t *testing.T, w, h int, white image.Rectangle) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{20, 20, 20, 255}
			if image.Pt(x, y).In(white) {
				c = color.NRGBA{255, 255, 255, 255}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func testSession(t *testing.T) *Session {
	t.Helper()
	return newSession(Config{
		Image: images.Reference{MimeType: "image/png", Data: pngBytes(t, 600, 500, image.Rectangle{}), Path: "/x/photo.png"},
		Spec:  &providers.MaskSpec{Model: "m", MinTiles: 256, MaxTiles: 4096, MaxRatio: 8},
	})
}

func submit(t *testing.T, s *Session, base []byte, masks [][]byte, prompts []string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if base != nil {
		f, _ := mw.CreateFormFile("base", "base.png")
		_, _ = f.Write(base)
	}
	for i, m := range masks {
		f, _ := mw.CreateFormFile("mask"+strconv.Itoa(i), "mask.png")
		_, _ = f.Write(m)
		_ = mw.WriteField("prompt"+strconv.Itoa(i), prompts[i])
	}
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/mask/submit", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)
	return rec
}

func TestSubmit(t *testing.T) {
	base := pngBytes(t, 600, 500, image.Rectangle{})
	spot := pngBytes(t, 600, 500, image.Rect(10, 10, 100, 100))

	cases := []struct {
		name    string
		masks   [][]byte
		prompts []string
		code    int
	}{
		{"no regions", nil, nil, http.StatusBadRequest},
		{"no prompt", [][]byte{spot}, []string{""}, http.StatusBadRequest},
		{"wrong size", [][]byte{pngBytes(t, 300, 500, image.Rect(0, 0, 50, 50))}, []string{"x"}, http.StatusBadRequest},
		{"all black", [][]byte{pngBytes(t, 600, 500, image.Rectangle{})}, []string{"x"}, http.StatusBadRequest},
	}
	for _, c := range cases {
		if rec := submit(t, testSession(t), base, c.masks, c.prompts); rec.Code != c.code {
			t.Errorf("%s: %d %s, want %d", c.name, rec.Code, rec.Body, c.code)
		}
	}

	s := testSession(t)
	if rec := submit(t, s, base, [][]byte{spot, spot}, []string{"a cup", "a plant"}); rec.Code != http.StatusAccepted {
		t.Fatalf("valid edit: %d %s", rec.Code, rec.Body)
	}
	edit, err := s.Wait(context.Background())
	if err != nil || len(edit.Regions) != 2 || edit.Regions[1].Prompt != "a plant" {
		t.Fatalf("Wait: %+v, %v", edit, err)
	}
	// One edit per round: a second submit is refused.
	if rec := submit(t, s, base, [][]byte{spot}, []string{"again"}); rec.Code != http.StatusConflict {
		t.Errorf("second submit: %d, want 409", rec.Code)
	}
}

func TestCancel(t *testing.T) {
	s := testSession(t)
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mask/cancel", nil))
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := s.Wait(ctx); err != ErrCancelled {
		t.Errorf("Wait after cancel: %v, want ErrCancelled", err)
	}
}

func TestStatusAndResults(t *testing.T) {
	s := testSession(t)
	file := filepath.Join(t.TempDir(), "out.png")
	if err := os.WriteFile(file, pngBytes(t, 4, 4, image.Rectangle{}), 0o644); err != nil {
		t.Fatal(err)
	}
	s.Finish([]string{file}, nil)

	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mask/status", nil))
	var st status
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.State != stateReady || len(st.Results) != 1 || st.Results[0].Name != "out.png" {
		t.Fatalf("status %+v", st)
	}
	rec = httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mask/result/0", nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" {
		t.Errorf("result: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	rec = httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mask/result/1", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("result 1 of 1: %d, want 404", rec.Code)
	}
}

func post(t *testing.T, s *Session, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

// Another round edits a result, the original, or the same image again.
func TestEditAgain(t *testing.T) {
	s := testSession(t)
	if rec := post(t, s, "/mask/round", `{"from":"result","index":0}`); rec.Code != http.StatusConflict {
		t.Errorf("round while editing: %d, want 409", rec.Code)
	}
	file := filepath.Join(t.TempDir(), "edited.png")
	if err := os.WriteFile(file, pngBytes(t, 640, 480, image.Rectangle{}), 0o644); err != nil {
		t.Fatal(err)
	}
	s.Finish([]string{file}, nil)
	for _, body := range []string{`{"from":"result","index":3}`, `{"from":"result","index":-1}`, `{"from":"elsewhere"}`} {
		if rec := post(t, s, "/mask/round", body); rec.Code != http.StatusBadRequest {
			t.Errorf("round %s: %d, want 400", body, rec.Code)
		}
	}
	if rec := post(t, s, "/mask/round", `{"from":"result","index":0}`); rec.Code != http.StatusNoContent {
		t.Fatalf("round: %d %s", rec.Code, rec.Body)
	}
	if s.Round() != 2 || s.Source() != SourceResult || s.current.Path != file || s.state != stateEditing {
		t.Errorf("after round: round %d, source %s, image %s, state %s", s.Round(), s.Source(), s.current.Path, s.state)
	}

	// After a failure, the same image again.
	s.Finish(nil, errors.New("boom"))
	if rec := post(t, s, "/mask/round", `{"from":"same"}`); rec.Code != http.StatusNoContent || s.current.Path != file || s.Round() != 3 {
		t.Errorf("try again: %d, image %s, round %d", rec.Code, s.current.Path, s.Round())
	}

	// From a result back to the image the session opened on.
	s.Finish([]string{file}, nil)
	if rec := post(t, s, "/mask/round", `{"from":"original"}`); rec.Code != http.StatusNoContent || s.current.Path != "/x/photo.png" || s.Source() != SourceOriginal {
		t.Errorf("original: %d, image %s, source %s", rec.Code, s.current.Path, s.Source())
	}
}

func TestWaitEnds(t *testing.T) {
	s := testSession(t)
	post(t, s, "/mask/close", "")
	if _, err := s.Wait(context.Background()); err != ErrClosed {
		t.Errorf("after close: %v, want ErrClosed", err)
	}
	// A page seen once and then quiet for pageTimeout has gone away.
	s = testSession(t)
	s.lastSeen = time.Now().Add(-pageTimeout - time.Second)
	if _, err := s.Wait(context.Background()); err != ErrGone {
		t.Errorf("quiet page: %v, want ErrGone", err)
	}
}

// A page that says it is leaving is gone after leaveGrace, unless it comes
// back first, as a reload does.
func TestLeave(t *testing.T) {
	s := testSession(t)
	post(t, s, "/mask/leave", "")
	if s.gone() {
		t.Fatal("gone at once after leaving")
	}
	s.mu.Lock()
	s.leaving = s.leaving.Add(-leaveGrace - time.Second)
	s.lastSeen = s.leaving
	s.mu.Unlock()
	if !s.gone() {
		t.Error("not gone after the grace period")
	}

	s = testSession(t)
	post(t, s, "/mask/leave", "")
	s.mu.Lock()
	s.leaving = s.leaving.Add(-leaveGrace - time.Second)
	s.mu.Unlock()
	post(t, s, "/mask/status", "") // the reloaded page checks in
	if s.gone() {
		t.Error("gone although the page came back")
	}
}

// After Done, an edit is refused rather than queued for a Wait that has
// returned.
func TestSubmitAfterClose(t *testing.T) {
	s := testSession(t)
	post(t, s, "/mask/close", "")
	base := pngBytes(t, 600, 500, image.Rectangle{})
	spot := pngBytes(t, 600, 500, image.Rect(10, 10, 50, 50))
	if rec := submit(t, s, base, [][]byte{spot}, []string{"x"}); rec.Code != http.StatusConflict {
		t.Errorf("submit after close: %d, want 409", rec.Code)
	}
}

// A run's context ends when the page goes away mid-run.
func TestWhileOpen(t *testing.T) {
	s := testSession(t)
	s.seen()
	ctx, stop := s.WhileOpen(context.Background())
	defer stop()
	s.mu.Lock()
	s.lastSeen = time.Now().Add(-pageTimeout - time.Second)
	s.mu.Unlock()
	select {
	case <-ctx.Done():
		if !errors.Is(context.Cause(ctx), ErrGone) {
			t.Errorf("cause %v, want ErrGone", context.Cause(ctx))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the run's context outlived the page")
	}

	// While the page is there, the run goes on until stopped.
	s = testSession(t)
	s.seen()
	ctx, stop = s.WhileOpen(context.Background())
	time.Sleep(1200 * time.Millisecond)
	if ctx.Err() != nil {
		t.Fatalf("cancelled with the page open: %v", context.Cause(ctx))
	}
	stop()
	if ctx.Err() == nil {
		t.Error("stop did not end the context")
	}
}
