package convert

import (
	"encoding/binary"
	"image"
	"strings"
)

// exifOrientation reads Orientation from JPEG Exif data or TIFF data
func exifOrientation(data []byte, ext string) int {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		return jpegExifOrientation(data)
	case ".tif", ".tiff":
		return tiffOrientation(data)
	default:
		return 1
	}
}

// jpegExifOrientation reads Orientation from a JPEG Exif APP1 segment
func jpegExifOrientation(data []byte) int {
	const exifPrefix = "Exif\x00\x00"
	if len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 {
		return 1
	}
	for off := 2; off+4 <= len(data); {
		if data[off] != 0xff {
			off++
			continue
		}
		for off < len(data) && data[off] == 0xff {
			off++
		}
		if off >= len(data) {
			return 1
		}
		marker := data[off]
		off++
		if marker == 0xd8 || marker == 0x01 || (marker >= 0xd0 && marker <= 0xd7) {
			continue
		}
		if off+2 > len(data) {
			return 1
		}
		length := int(binary.BigEndian.Uint16(data[off : off+2]))
		if length < 2 || off+length > len(data) {
			return 1
		}
		payload := data[off+2 : off+length]
		if marker == 0xe1 && len(payload) >= len(exifPrefix) && string(payload[:len(exifPrefix)]) == exifPrefix {
			return tiffOrientation(payload[len(exifPrefix):])
		}
		off += length
	}
	return 1
}

// tiffOrientation reads Orientation from a TIFF header and its first IFD
func tiffOrientation(data []byte) int {
	if len(data) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	if order.Uint16(data[2:4]) != 42 {
		return 1
	}
	ifd := int(order.Uint32(data[4:8]))
	if ifd < 0 || ifd+2 > len(data) {
		return 1
	}
	count := int(order.Uint16(data[ifd : ifd+2]))
	for i := 0; i < count; i++ {
		entry := ifd + 2 + i*12
		if entry+12 > len(data) {
			break
		}
		tag := order.Uint16(data[entry : entry+2])
		typ := order.Uint16(data[entry+2 : entry+4])
		num := order.Uint32(data[entry+4 : entry+8])
		if tag == 0x0112 && typ == 3 && num == 1 {
			value := order.Uint16(data[entry+8 : entry+10])
			if value >= 1 && value <= 8 {
				return int(value)
			}
			return 1
		}
	}
	return 1
}

// applyOrientation rotates and flips src according to EXIF Orientation
func applyOrientation(src image.Image, orientation int) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	dw, dh := w, h
	if orientation >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := orientationCoord(x, y, w, h, orientation)
			dst.Set(dx, dy, src.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}
	return dst
}

// orientationCoord maps a source pixel to its destination coordinate
func orientationCoord(x, y, w, h, orientation int) (int, int) {
	switch orientation {
	case 1:
		return x, y
	case 2:
		return w - 1 - x, y
	case 3:
		return w - 1 - x, h - 1 - y
	case 4:
		return x, h - 1 - y
	case 5: // transpose along the main diagonal
		return y, x
	case 6: // rotate 90 degrees clockwise
		return h - 1 - y, x
	case 7: // transpose along the anti diagonal
		return h - 1 - y, w - 1 - x
	case 8: // rotate 270 degrees clockwise
		return y, w - 1 - x
	default:
		return x, y
	}
}
