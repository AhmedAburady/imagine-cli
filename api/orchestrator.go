// Package api owns the orchestrator: it takes a resolved Provider, a Request,
// and orchestration-only parameters (output folder, filename rules, total
// count), fans out provider calls in parallel while respecting MaxBatchN,
// writes each image to disk, and returns a per-image result summary.
package api

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// Params holds orchestration-only settings — things no provider needs to know.
type Params struct {
	OutputFolder     string
	OutputFilename   string // -f
	NumImages        int    // total, across all batches
	PreserveFilename bool   // -r
	RefInputPath     string // original -i path, used by -r

	// MaxParallel caps in-flight provider calls within this run. 0
	// (default) means unlimited — every batch fires immediately, the
	// pre-existing behaviour. Ignored when Sem is non-nil.
	MaxParallel int

	// Sem, when non-nil, is a shared concurrency semaphore — the batch
	// runner creates one and passes the same channel into every entry's
	// orchestrator call so a single --max-parallel cap covers both the
	// per-entry and per-image axes. Single-shot leaves this nil and the
	// orchestrator builds a private sem from MaxParallel.
	Sem chan struct{}

	// Progress, when non-nil, receives each result in completion order and is closed when the run finishes.
	// Sends are synchronous: it MUST be buffered to >= NumImages or drained concurrently, else RunGeneration blocks.
	Progress chan<- GenerationResult

	// Metadata, when non-empty, is embedded into PNG output (--embed-metadata); a no-op for other formats.
	Metadata []images.TextTag

	// Written, when non-nil, is shared by every RunGeneration of one batch so
	// no output overwrites a file another entry saved; nil gets a private one.
	Written *Written
}

// Written records the files a run has saved. A run never overwrites its own
// output: batch validation rules the known clashes out before any call, and
// this catches anything it cannot predict. Safe for concurrent use.
type Written struct {
	mu    sync.Mutex
	paths map[string]bool
}

// NewWritten returns an empty registry for one run.
func NewWritten() *Written { return &Written{paths: map[string]bool{}} }

// claim reserves path for this run; false means the run already wrote it.
// Case-insensitive, as the macOS and Windows default filesystems are. A nil
// registry tracks nothing (RunGeneration always sets one).
func (w *Written) claim(path string) bool {
	if w == nil {
		return true
	}
	key := strings.ToLower(images.RealPath(path))
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.paths[key] {
		return false
	}
	w.paths[key] = true
	return true
}

// GenerationResult is the outcome of a single image request/save.
type GenerationResult struct {
	Index     int
	ImageData []byte // the first file's bytes
	Filename  string
	Extra     []string // further files the same output saved, in response order
	Error     error
	Duration  time.Duration // wall time of the provider call that produced this image

	metadataEmbedded bool // whether saveOne embedded requested metadata in every file
}

// GenerationOutput wraps the full run.
type GenerationOutput struct {
	Results      []GenerationResult
	OutputFolder string
	Elapsed      time.Duration

	// MetadataSkipped is true when Metadata was requested but a saved image wasn't PNG, so nothing was embedded.
	MetadataSkipped bool
}

// RunGeneration dispatches NumImages through the given Provider, batching at
// Info().Capabilities.MaxBatchN. Each batch runs in its own goroutine; each
// successful image is saved to disk using ResolveFilename's precedence rules.
// ctx cancels in-flight HTTP (Ctrl+C via fang).
func RunGeneration(ctx context.Context, provider providers.Provider, request providers.Request, params Params) GenerationOutput {
	startTime := time.Now()

	if params.Progress != nil {
		defer close(params.Progress)
	}

	// An absolute -f names its own folder; split it so the results table
	// shows the file name and the folder line shows where it went.
	if filepath.IsAbs(params.OutputFilename) {
		params.OutputFolder, params.OutputFilename = filepath.Dir(params.OutputFilename), filepath.Base(params.OutputFilename)
	}

	// Create every target directory before any paid call: a relative -f may
	// nest a directory under -o.
	dirs := []string{params.OutputFolder}
	if params.OutputFilename != "" {
		dirs = append(dirs, filepath.Dir(images.OutputPath(params.OutputFolder, params.OutputFilename)))
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return GenerationOutput{
				Results: []GenerationResult{{
					Index: 0,
					Error: fmt.Errorf("failed to create output folder: %w", err),
				}},
				OutputFolder: params.OutputFolder,
				Elapsed:      time.Since(startTime),
			}
		}
	}

	if params.Written == nil {
		params.Written = NewWritten()
	}

	// Plan batches: for providers with MaxBatchN=1 (Gemini/Vertex), this
	// yields NumImages batches of size 1. For MaxBatchN=10 (OpenAI), fewer
	// bigger batches.
	maxBatch := max(provider.Info().Capabilities.MaxBatchN, 1)
	var batchSizes []int
	remaining := params.NumImages
	for remaining > 0 {
		size := min(remaining, maxBatch)
		batchSizes = append(batchSizes, size)
		remaining -= size
	}

	var wg sync.WaitGroup
	resultsChan := make(chan GenerationResult, params.NumImages)

	// Sliding-window concurrency cap. Caller-supplied sem wins (batch
	// mode shares one across all entries); else build a private one
	// from MaxParallel. nil = unlimited, the original behaviour.
	sem := params.Sem
	if sem == nil && params.MaxParallel > 0 {
		sem = make(chan struct{}, params.MaxParallel)
	}

	globalIndex := 0
	for _, size := range batchSizes {
		startIndex := globalIndex
		globalIndex += size

		req := request
		req.N = size
		batchSize := size

		wg.Go(func() {
			release, err := acquire(ctx, sem)
			if err != nil {
				for i := range batchSize {
					resultsChan <- GenerationResult{Index: startIndex + i, Error: err}
				}
				return
			}
			defer release()

			t0 := time.Now()
			resp, err := provider.Generate(ctx, req)
			dur := time.Since(t0)
			if err != nil {
				for i := range batchSize {
					resultsChan <- GenerationResult{Index: startIndex + i, Error: err, Duration: dur}
				}
				return
			}

			for i, img := range resp.Images {
				if i >= batchSize {
					// Provider returned more images than requested; ignore extras.
					break
				}
				res := GenerationResult{Index: startIndex + i, Duration: dur}
				saveOne(&res, img, params)
				resultsChan <- res
			}

			// If the provider returned fewer images than requested, fill the gap
			// so the per-image error surfaces to the user.
			for i := len(resp.Images); i < batchSize; i++ {
				resultsChan <- GenerationResult{
					Index:    startIndex + i,
					Error:    fmt.Errorf("provider returned only %d of %d requested images", len(resp.Images), batchSize),
					Duration: dur,
				}
			}
		})
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()
	return collect(resultsChan, params.Progress, len(params.Metadata) > 0, params.OutputFolder, startTime)
}

// acquire takes a slot of the sliding-window concurrency cap; a nil sem is
// unlimited. It fails only when ctx is cancelled while waiting.
func acquire(ctx context.Context, sem chan struct{}) (release func(), err error) {
	if sem == nil {
		return func() {}, nil
	}
	select {
	case sem <- struct{}{}:
		return func() { <-sem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// collect drains a run's results, forwarding each to progress when set.
func collect(results <-chan GenerationResult, progress chan<- GenerationResult, metadata bool, folder string, start time.Time) GenerationOutput {
	out := GenerationOutput{OutputFolder: folder}
	for r := range results {
		out.Results = append(out.Results, r)
		if metadata && r.Error == nil && !r.metadataEmbedded {
			out.MetadataSkipped = true // metadata requested but EmbedPNGText no-op'd (non-PNG)
		}
		if progress != nil {
			progress <- r
		}
	}
	out.Elapsed = time.Since(start)
	return out
}

// sink is where saveFiles writes one run's files.
type sink struct {
	folder   string
	metadata []images.TextTag
	written  *Written
}

// saveOne resolves a generated output's filename (honouring -f, -r, and
// default rules) and saves its files.
func saveOne(res *GenerationResult, img providers.GeneratedImage, params Params) {
	want := images.ResolveFilename(images.FilenameParams{
		Custom:       params.OutputFilename,
		Preserve:     params.PreserveFilename,
		RefInputPath: params.RefInputPath,
		Index:        res.Index,
		Total:        params.NumImages,
	})
	saveFiles(res, img, want, sink{params.OutputFolder, params.Metadata, params.Written})
}

// saveFiles converts each file of one output to the format want asks for and
// writes them all. Files after the first keep the plain name when their
// format differs (poster.svg, poster.png) and get _part<k> otherwise
// (poster_part2.png). Mutates res on success or sets res.Error on failure.
func saveFiles(res *GenerationResult, img providers.GeneratedImage, want string, to sink) {
	files := append([]providers.File{img.File}, img.Extra...)
	names := make([]string, 0, len(files))
	embedded := true
	// Every file saved is reported, even when a later one fails: the result
	// names them and its error says which are on disk.
	defer func() {
		if len(names) > 0 {
			res.Filename, res.Extra = names[0], names[1:]
		}
		if res.Error != nil && len(names) > 0 {
			res.Error = fmt.Errorf("%w (saved: %s)", res.Error, strings.Join(names, ", "))
		}
	}()
	for i, f := range files {
		filename, data, err := encode(want, f)
		if err != nil {
			res.Error = err
			return
		}
		if slices.Contains(names, filename) {
			filename = images.PartName(filename, i+1)
		}

		ok := false
		if len(to.metadata) > 0 {
			data, ok = images.EmbedPNGText(data, to.metadata) // no-op for non-PNG
		}
		embedded = embedded && ok

		path := images.OutputPath(to.folder, filename)
		if !to.written.claim(path) {
			res.Error = fmt.Errorf("not saved: %s was already written by this run (rename the entry or its filename)", path)
			return
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			res.Error = fmt.Errorf("failed to save: %w", err)
			return
		}
		names = append(names, filename)
		if i == 0 {
			res.ImageData = data
		}
	}
	res.metadataEmbedded = embedded
}

// encode makes a file's bytes match the extension want asks for where the
// standard library can; MatchExt then fixes the name for anything left
// (there is no WebP encoder; CheckOutputFormat already rejects .webp where
// needed). SVG is written as returned, under .svg.
func encode(want string, f providers.File) (string, []byte, error) {
	if f.MimeType == images.MIMESVG {
		return images.WithExt(want, ".svg"), f.Data, nil
	}
	data := f.Data
	switch strings.ToLower(filepath.Ext(want)) {
	case ".jpg", ".jpeg":
		converted, err := images.ConvertToJPEG(data)
		if err != nil {
			return "", nil, fmt.Errorf("failed to convert to JPEG: %w", err)
		}
		data = converted
	case ".png", ".webp":
		converted, err := images.ConvertToPNG(data)
		if err != nil {
			return "", nil, fmt.Errorf("failed to convert to PNG: %w", err)
		}
		data = converted
	}
	return images.MatchExt(want, data), data, nil
}
