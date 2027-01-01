package service

import (
	"bytes"
	"encoding/binary"
)

// jpegOrientation returns how a JPEG photo must be turned, from 1 to 8 as in the
// EXIF standard. 1 means not at all, and is also the answer for a photo that does
// not say it, or says it wrongly.
func jpegOrientation(data []byte) int {
	// A JPEG file starts with two bytes, then segments: 0xFF, a marker, and a
	// length of two bytes that counts itself.
	for rest := data[min(2, len(data)):]; len(rest) >= 4 && rest[0] == 0xFF; {
		marker, length := rest[1], int(binary.BigEndian.Uint16(rest[2:]))
		if marker == 0xDA || length < 2 || len(rest) < 2+length {
			return 1 // the picture itself starts, or the file is broken
		}
		if exif, ok := bytes.CutPrefix(rest[4:2+length], []byte("Exif\x00\x00")); marker == 0xE1 && ok {
			return exifOrientation(exif)
		}
		rest = rest[2+length:]
	}
	return 1
}

// exifOrientation looks for the orientation in the first list of a TIFF header.
func exifOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.BigEndian
	if tiff[0] == 'I' {
		order = binary.LittleEndian
	}
	start := uint64(order.Uint32(tiff[4:]))
	if start+2 > uint64(len(tiff)) {
		return 1
	}
	count := int(order.Uint16(tiff[start:]))
	entries := tiff[start+2:]
	const entrySize, orientationTag, shortType = 12, 0x0112, 3
	for ; count > 0 && len(entries) >= entrySize; count-- {
		if order.Uint16(entries) == orientationTag && order.Uint16(entries[2:]) == shortType {
			if value := int(order.Uint16(entries[8:])); value >= 1 && value <= 8 {
				return value
			}
			return 1
		}
		entries = entries[entrySize:]
	}
	return 1
}
