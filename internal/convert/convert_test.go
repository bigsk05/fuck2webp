package convert

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	xwebp "golang.org/x/image/webp"

	"fuck2webp/internal/apperr"
)

// makeTestImage builds an opaque gradient image
func makeTestImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(x*7 + y*3),
				G: uint8(x*3 + y*11),
				B: uint8(x*13 + y*5),
				A: 255,
			})
		}
	}
	return img
}

// encodeSource encodes img with the encoder for ext
func encodeSource(t *testing.T, ext string, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	var err error
	switch ext {
	case ".png":
		err = png.Encode(&buf, img)
	case ".jpg", ".jpeg":
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95})
	case ".bmp":
		err = bmp.Encode(&buf, img)
	case ".tif", ".tiff":
		err = tiff.Encode(&buf, img, nil)
	default:
		t.Fatalf("format not covered by test: %s", ext)
	}
	if err != nil {
		t.Fatalf("encode test image %s failed: %v", ext, err)
	}
	return buf.Bytes()
}

// assertWebP checks the RIFF and WEBP container markers
func assertWebP(t *testing.T, data []byte) {
	t.Helper()
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		t.Fatalf("output is not a WebP container: %q", data[:min(len(data), 12)])
	}
}

// TestConvertAllSupportedFormats checks conversion for every supported extension
func TestConvertAllSupportedFormats(t *testing.T) {
	src := makeTestImage(24, 18)
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".bmp", ".tif", ".tiff"} {
		t.Run(ext, func(t *testing.T) {
			input := encodeSource(t, ext, src)
			var out bytes.Buffer
			if err := Convert(bytes.NewReader(input), ext, &out, Options{Lossless: true}); err != nil {
				t.Fatalf("convert failed: %v", err)
			}
			assertWebP(t, out.Bytes())
			got, err := xwebp.Decode(bytes.NewReader(out.Bytes()))
			if err != nil {
				t.Fatalf("decode output failed: %v", err)
			}
			if got.Bounds().Dx() != 24 || got.Bounds().Dy() != 18 {
				t.Fatalf("unexpected output bounds: %v", got.Bounds())
			}
		})
	}
}

// TestLosslessRoundTrip checks that lossless encoding preserves pixel values
func TestLosslessRoundTrip(t *testing.T) {
	src := makeTestImage(32, 24)
	var out bytes.Buffer
	if err := Encode(&out, src, Options{Lossless: true}); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	got, err := xwebp.Decode(bytes.NewReader(out.Bytes()))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			wantR, wantG, wantB, wantA := src.At(x, y).RGBA()
			gotR, gotG, gotB, gotA := got.At(x, y).RGBA()
			if wantR != gotR || wantG != gotG || wantB != gotB || wantA != gotA {
				t.Fatalf("pixel (%d,%d) mismatch: want=%v got=%v", x, y,
					[]uint32{wantR, wantG, wantB, wantA}, []uint32{gotR, gotG, gotB, gotA})
			}
		}
	}
}

// TestQualityAffectsSize checks that higher quality produces a larger file
func TestQualityAffectsSize(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 128, 128))
	state := uint32(1)
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			state = state*1664525 + 1013904223
			v := uint8(state >> 24)
			img.SetRGBA(x, y, color.RGBA{R: v, G: uint8(v >> 1), B: uint8(v ^ 0xff), A: 255})
		}
	}
	var low, high, zero bytes.Buffer
	if err := Encode(&low, img, Options{Quality: 10}); err != nil {
		t.Fatal(err)
	}
	if err := Encode(&high, img, Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	if err := Encode(&zero, img, Options{Quality: 0}); err != nil {
		t.Fatal(err)
	}
	assertWebP(t, low.Bytes())
	assertWebP(t, high.Bytes())
	assertWebP(t, zero.Bytes())
	if high.Len() <= low.Len() {
		t.Fatalf("higher quality should be larger: q10=%d q95=%d", low.Len(), high.Len())
	}
	if zero.Len() >= high.Len() {
		t.Fatalf("zero quality should not use the encoder default: q0=%d q95=%d", zero.Len(), high.Len())
	}
}

// tiffWithOrientation builds a minimal TIFF with one Orientation entry
func tiffWithOrientation(order binary.ByteOrder, orientation uint16) []byte {
	b := make([]byte, 26)
	if order == binary.LittleEndian {
		copy(b[:2], "II")
	} else {
		copy(b[:2], "MM")
	}
	order.PutUint16(b[2:4], 42)
	order.PutUint32(b[4:8], 8)
	order.PutUint16(b[8:10], 1)
	order.PutUint16(b[10:12], 0x0112)
	order.PutUint16(b[12:14], 3)
	order.PutUint32(b[14:18], 1)
	order.PutUint16(b[18:20], orientation)
	return b
}

// TestExifOrientation checks Orientation parsing for TIFF and JPEG Exif
func TestExifOrientation(t *testing.T) {
	for name, order := range map[string]binary.ByteOrder{"II": binary.LittleEndian, "MM": binary.BigEndian} {
		t.Run(name, func(t *testing.T) {
			if got := exifOrientation(tiffWithOrientation(order, 6), ".tiff"); got != 6 {
				t.Fatalf("TIFF orientation = %d, want 6", got)
			}
			payload := append([]byte("Exif\x00\x00"), tiffWithOrientation(order, 8)...)
			jpegData := []byte{0xff, 0xd8, 0xff, 0xe1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
			jpegData = append(jpegData, payload...)
			if got := exifOrientation(jpegData, ".jpg"); got != 8 {
				t.Fatalf("JPEG Exif orientation = %d, want 8", got)
			}
		})
	}
}

// TestApplyOrientation checks the pixel mapping for a clockwise rotation
func TestApplyOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 2; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x + 1), G: uint8(y + 1), A: 255})
		}
	}
	got := applyOrientation(src, 6)
	if got.Bounds().Dx() != 3 || got.Bounds().Dy() != 2 {
		t.Fatalf("unexpected rotated bounds: %v", got.Bounds())
	}
	r, g, _, _ := got.At(1, 0).RGBA()
	if r>>8 != 1 || g>>8 != 2 {
		t.Fatalf("unexpected rotated colour at (1,0): r=%d g=%d", r>>8, g>>8)
	}
}

// TestUnsupportedExt checks extension filtering and wrapped decode errors
func TestUnsupportedExt(t *testing.T) {
	if SupportedExt(".webp") || SupportedExt(".gif") {
		t.Fatal("unsupported extensions should be rejected")
	}
	if !SupportedExt(".JPG") || !SupportedExt(".TIFF") {
		t.Fatal("extension check should be case insensitive")
	}
	if _, err := Decode(bytes.NewReader(nil), ".gif"); !errors.Is(err, apperr.ErrUnsupportedFormat) {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := Decode(bytes.NewReader([]byte("bad")), ".png"); !errors.Is(err, apperr.ErrDecode) {
		t.Fatalf("unexpected error: %v", err)
	}
}
