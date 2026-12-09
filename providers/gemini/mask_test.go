package gemini

import (
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/images"
)

// A mask edit's calls ask for PNG whatever -f says, so a JPEG output isn't
// re-compressed between regions; the original options are left as they are.
func TestForMaskChain(t *testing.T) {
	opts := &Options{Model: ModelNB3, OutputMIME: images.MIMEJPEG}
	chain := opts.ForMaskChain()
	if chain.OutputMIME != images.MIMEPNG {
		t.Errorf("chain asks for %s, want PNG", chain.OutputMIME)
	}
	if opts.OutputMIME != images.MIMEJPEG || chain.Model != opts.Model {
		t.Errorf("original changed or model lost: %+v / %+v", opts, chain)
	}
}
