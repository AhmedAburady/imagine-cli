package images

import "testing"

// jpegWithOrientation builds the smallest JPEG prefix carrying EXIF tag 0x0112.
func jpegWithOrientation(v byte, bigEndian bool) []byte {
	tiff := []byte{'I', 'I', 0x2A, 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, v, 0, 0, 0, 0, 0, 0, 0}
	if bigEndian {
		tiff = []byte{'M', 'M', 0, 0x2A, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, v, 0, 0, 0, 0, 0, 0}
	}
	seg := append([]byte("Exif\x00\x00"), tiff...)
	n := len(seg) + 2
	out := []byte{0xFF, 0xD8, 0xFF, 0xE1, byte(n >> 8), byte(n)}
	out = append(out, seg...)
	return append(out, 0xFF, 0xDA, 0, 2)
}

func TestJPEGOrientation(t *testing.T) {
	for _, be := range []bool{false, true} {
		for _, v := range []byte{1, 3, 6, 8} {
			if got := JPEGOrientation(jpegWithOrientation(v, be)); got != int(v) {
				t.Errorf("bigEndian=%v orientation %d: got %d", be, v, got)
			}
		}
	}
	for name, data := range map[string][]byte{
		"png":       []byte("\x89PNG\r\n\x1a\n"),
		"no exif":   {0xFF, 0xD8, 0xFF, 0xDA, 0, 2},
		"truncated": {0xFF, 0xD8, 0xFF, 0xE1, 0x40, 0},
		"empty":     nil,
	} {
		if got := JPEGOrientation(data); got != 1 {
			t.Errorf("%s: got %d, want 1", name, got)
		}
	}
}
