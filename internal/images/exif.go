package images

import (
	"bytes"
	"encoding/binary"
)

// JPEGOrientation returns a JPEG's EXIF orientation (1 to 8), or 1 when it
// has none or is not a JPEG. Values 5 to 8 swap width and height on display.
func JPEGOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	for i := 2; i+4 <= len(data); {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		size := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if marker == 0xDA || size < 2 || i+2+size > len(data) { // start of scan: no EXIF ahead
			return 1
		}
		seg := data[i+4 : i+2+size]
		if marker == 0xE1 && bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 1
}

// tiffOrientation reads tag 0x0112 from IFD0 of a TIFF block.
func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 1
	}
	// Compared as uint64: on a 32-bit build a large offset would turn
	// negative as an int and slip past the bound.
	off32 := uint64(bo.Uint32(t[4:8]))
	if off32+2 > uint64(len(t)) {
		return 1
	}
	ifd := int(off32)
	n := int(bo.Uint16(t[ifd : ifd+2]))
	for e := 0; e < n; e++ {
		off := ifd + 2 + e*12
		if off+12 > len(t) {
			return 1
		}
		if bo.Uint16(t[off:off+2]) == 0x0112 {
			if v := int(bo.Uint16(t[off+8 : off+10])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}
