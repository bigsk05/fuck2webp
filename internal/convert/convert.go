// Package convert decodes images and encodes them as WebP
package convert

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"strings"

	webp "github.com/linzeyan/webp-go"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"

	"fuck2webp/internal/apperr"
)

// Options controls WebP encoding
type Options struct {
	// Lossless enables VP8L lossless encoding
	Lossless bool
	// Quality sets lossy quality from 0 to 100
	Quality float32
}

// DefaultQuality is the lossy quality used by the command line
const DefaultQuality float32 = 80

// minLossyQuality keeps zero CLI quality distinct from the encoder default
const minLossyQuality float32 = 0.01

// SupportedExt reports whether ext is a supported input extension
func SupportedExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg", ".bmp", ".tif", ".tiff":
		return true
	default:
		return false
	}
}

// Decode reads an image from r and applies EXIF orientation
func Decode(r io.Reader, ext string) (image.Image, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, apperr.WithContext(apperr.Wrap(apperr.ErrInput, err), "read input")
	}

	var img image.Image
	switch strings.ToLower(ext) {
	case ".png":
		img, err = png.Decode(bytes.NewReader(data))
	case ".jpg", ".jpeg":
		img, err = jpeg.Decode(bytes.NewReader(data))
	case ".bmp":
		img, err = bmp.Decode(bytes.NewReader(data))
	case ".tif", ".tiff":
		img, err = tiff.Decode(bytes.NewReader(data))
	default:
		return nil, apperr.WithResourceID(
			apperr.WithContext(apperr.ErrUnsupportedFormat, "unsupported input format"),
			ext,
		)
	}
	if err != nil {
		return nil, apperr.WithResourceID(
			apperr.WithContext(apperr.Wrap(apperr.ErrDecode, err), "decode input"),
			ext,
		)
	}

	if orientation := exifOrientation(data, ext); orientation != 1 {
		img = applyOrientation(img, orientation)
	}
	return img, nil
}

// Encode writes img to w as WebP
func Encode(w io.Writer, img image.Image, o Options) error {
	quality := clampQuality(o.Quality)
	if !o.Lossless && quality == 0 {
		quality = minLossyQuality
	}
	err := webp.Encode(w, img, &webp.Options{
		Lossy:   !o.Lossless,
		Quality: quality,
	})
	if err != nil {
		return apperr.WithContext(apperr.Wrap(apperr.ErrEncode, err), "encode webp")
	}
	return nil
}

// Convert decodes src and writes the WebP result to dst
func Convert(src io.Reader, ext string, dst io.Writer, o Options) error {
	img, err := Decode(src, ext)
	if err != nil {
		return err
	}
	return Encode(dst, img, o)
}

// clampQuality limits quality to the supported range
func clampQuality(quality float32) float32 {
	if quality < 0 {
		return 0
	}
	if quality > 100 {
		return 100
	}
	return quality
}
