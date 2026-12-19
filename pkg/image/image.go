package image

import (
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/terminal"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	jpegQuality    = 90
	pngCompression = png.BestCompression
)

// Convert converts an image to JPEG or PNG and saves it
// in the project's metadata folder.
func Convert(source string) error {
	if err := ensure.IsFile(&source); err != nil {
		return errs.ErrImageConvert
	}

	p, err := resolver.Project()
	if err != nil {
		return errs.ErrImageConvert
	}

	img, err := decode(source)
	if err != nil {
		return errs.ErrImageConvert
	}

	folder := filepath.Join(
		string(p.RootFolder),
		layout.Get(layout.FLDMeta),
	)

	ext := ".jpg"

	if hasTransparency(img) {
		ext = ".png"
	}

	name := filepath.Base(source)
	name = strings.TrimSuffix(name, filepath.Ext(name))

	target := filepath.Join(folder, name+ext)

	if err := write(img, target); err != nil {
		return errs.ErrImageConvert
	}

	terminal.Success("Image converted: %q", target)

	return nil
}

// decode reads and decodes an image from the specified file.
func decode(source string) (image.Image, error) {
	input, err := os.Open(source)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not open source image.")
		return nil, errs.ErrImageConvert
	}

	defer input.Close()

	img, _, err := image.Decode(input)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not decode source image.")
		return nil, errs.ErrImageConvert
	}

	return img, nil
}

// hasTransparency reports whether the image contains
// transparent or partially transparent pixels.
func hasTransparency(img image.Image) bool {
	if opaque, ok := img.(interface{ Opaque() bool }); ok {
		return !opaque.Opaque()
	}

	bounds := img.Bounds()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := img.At(x, y).RGBA()

			if alpha != 0xffff {
				return true
			}
		}
	}

	return false
}

// write encodes and saves the image using a temporary file.
func write(img image.Image, target string) error {
	output, err := os.CreateTemp(
		filepath.Dir(target),
		".writeit-image-*",
	)

	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not create temporary image file.")
		return errs.ErrImageConvert
	}

	tempPath := output.Name()

	defer os.Remove(tempPath)
	defer output.Close()

	if err := encode(output, img, filepath.Ext(target)); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not encode image.")
		return errs.ErrImageConvert
	}

	if err := output.Close(); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not close image file.")
		return errs.ErrImageConvert
	}

	if err := os.Rename(tempPath, target); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not save converted image.")
		return errs.ErrImageConvert
	}

	return nil
}

// encode encodes an image using the specified output format.
func encode(w io.Writer, img image.Image, ext string) error {
	switch ext {
	case ".png":
		return encodePNG(w, img)
	case ".jpg":
		return encodeJPEG(w, img)
	default:
		return errs.ErrImageConvert
	}
}

// encodeJPEG encodes an image using the default JPEG quality.
func encodeJPEG(w io.Writer, img image.Image) error {
	return jpeg.Encode(w, img, &jpeg.Options{
		Quality: jpegQuality,
	})
}

// encodePNG encodes an image using the default PNG compression.
func encodePNG(w io.Writer, img image.Image) error {
	encoder := png.Encoder{
		CompressionLevel: pngCompression,
	}

	return encoder.Encode(w, img)
}
