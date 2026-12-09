package api

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// UpscaleParams holds the orchestration-only settings of one upscale run.
type UpscaleParams struct {
	OutputFolder string
	Filenames    []string // one per input image, in input order; an absolute name is used as written
	Size         string
	OutputMIME   string
	MaxInputs    int // images per provider call
	MaxParallel  int // cap on in-flight calls; 0 is unlimited

	// Progress, when non-nil, receives each result in completion order and is
	// closed when the run finishes. It must be buffered to >= len(Filenames).
	Progress chan<- GenerationResult

	// Metadata, when non-empty, is embedded into PNG output.
	Metadata []images.TextTag
}

// RunUpscale upscales every input, MaxInputs per call with the calls in
// parallel, and saves output i under Filenames[i]. Result Index is the input
// index.
func RunUpscale(ctx context.Context, up providers.Upscaler, inputs []images.Reference, params UpscaleParams) GenerationOutput {
	start := time.Now()
	if params.Progress != nil {
		defer close(params.Progress)
	}

	failAll := func(err error) GenerationOutput {
		return GenerationOutput{
			Results:      []GenerationResult{{Error: err}},
			OutputFolder: params.OutputFolder,
			Elapsed:      time.Since(start),
		}
	}
	if len(params.Filenames) != len(inputs) {
		return failAll(fmt.Errorf("%d output names for %d inputs", len(params.Filenames), len(inputs)))
	}
	// One absolute -f names its own folder; split it so the results table
	// shows the file name and the folder line shows where it went.
	if len(params.Filenames) == 1 && filepath.IsAbs(params.Filenames[0]) {
		params.OutputFolder = filepath.Dir(params.Filenames[0])
		params.Filenames = []string{filepath.Base(params.Filenames[0])}
	}
	for _, name := range params.Filenames {
		if err := os.MkdirAll(filepath.Dir(images.OutputPath(params.OutputFolder, name)), 0755); err != nil {
			return failAll(fmt.Errorf("failed to create output folder: %w", err))
		}
	}

	var sem chan struct{}
	if params.MaxParallel > 0 {
		sem = make(chan struct{}, params.MaxParallel)
	}
	to := sink{params.OutputFolder, params.Metadata, NewWritten()}
	results := make(chan GenerationResult, len(inputs))
	var wg sync.WaitGroup
	for first := 0; first < len(inputs); first += max(params.MaxInputs, 1) {
		chunk := inputs[first:min(first+max(params.MaxInputs, 1), len(inputs))]
		wg.Go(func() {
			fail := func(err error, dur time.Duration) {
				for i := range chunk {
					results <- GenerationResult{Index: first + i, Error: err, Duration: dur}
				}
			}
			release, err := acquire(ctx, sem)
			if err != nil {
				fail(err, 0)
				return
			}
			defer release()

			t0 := time.Now()
			resp, err := up.Upscale(ctx, providers.UpscaleRequest{Images: chunk, Size: params.Size, OutputMIME: params.OutputMIME})
			dur := time.Since(t0)
			if err != nil {
				fail(err, dur)
				return
			}
			if len(resp.Images) != len(chunk) {
				fail(fmt.Errorf("the provider returned %d images for %d inputs", len(resp.Images), len(chunk)), dur)
				return
			}
			for i, img := range resp.Images {
				res := GenerationResult{Index: first + i, Duration: dur}
				saveFiles(&res, img, params.Filenames[first+i], to)
				results <- res
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return collect(results, params.Progress, len(params.Metadata) > 0, params.OutputFolder, start)
}
