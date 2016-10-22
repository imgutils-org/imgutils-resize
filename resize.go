// Package resize provides image resizing with various interpolation methods.
package resize

import (
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"

	"golang.org/x/image/draw"
)

// Interpolation defines the resizing algorithm to use.
type Interpolation int

const (
	// NearestNeighbor is fastest but lowest quality.
	NearestNeighbor Interpolation = iota
	// Bilinear provides decent quality with good performance.
	Bilinear
	// CatmullRom provides high quality results.
	CatmullRom
)

// Options configures the resize operation.
type Options struct {
	Width         int
	Height        int
	Interpolation Interpolation
	MaintainRatio bool
}

// Resize scales an image to the specified dimensions.
func Resize(src image.Image, opts Options) image.Image {
	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	newW := opts.Width
	newH := opts.Height

	if opts.MaintainRatio {
		ratio := float64(srcW) / float64(srcH)
		if opts.Width > 0 && opts.Height > 0 {
			if float64(opts.Width)/float64(opts.Height) > ratio {
				newW = int(float64(opts.Height) * ratio)
			} else {
				newH = int(float64(opts.Width) / ratio)
			}
		} else if opts.Width > 0 {
			newH = int(float64(opts.Width) / ratio)
		} else if opts.Height > 0 {
			newW = int(float64(opts.Height) * ratio)
		}
	}

	if newW <= 0 {
		newW = srcW
	}
	if newH <= 0 {
		newH = srcH
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))

	var scaler draw.Scaler
	switch opts.Interpolation {
	case NearestNeighbor:
		scaler = draw.NearestNeighbor
	case Bilinear:
		scaler = draw.BiLinear
	default:
		scaler = draw.CatmullRom
	}

	scaler.Scale(dst, dst.Bounds(), src, srcBounds, draw.Over, nil)
	return dst
}

// ResizeToWidth resizes an image to a specific width, maintaining aspect ratio.
func ResizeToWidth(src image.Image, width int) image.Image {
	return Resize(src, Options{
		Width:         width,
		MaintainRatio: true,
		Interpolation: CatmullRom,
	})
}

// ResizeToHeight resizes an image to a specific height, maintaining aspect ratio.
func ResizeToHeight(src image.Image, height int) image.Image {
	return Resize(src, Options{
		Height:        height,
		MaintainRatio: true,
		Interpolation: CatmullRom,
	})
}

// ResizeToFit resizes an image to fit within the specified dimensions,
// maintaining aspect ratio.
func ResizeToFit(src image.Image, maxWidth, maxHeight int) image.Image {
	return Resize(src, Options{
		Width:         maxWidth,
		Height:        maxHeight,
		MaintainRatio: true,
		Interpolation: CatmullRom,
	})
}

// ResizeExact resizes an image to exact dimensions, ignoring aspect ratio.
func ResizeExact(src image.Image, width, height int) image.Image {
	return Resize(src, Options{
		Width:         width,
		Height:        height,
		MaintainRatio: false,
		Interpolation: CatmullRom,
	})
}

// ResizeFromFile reads an image file and resizes it.
func ResizeFromFile(path string, opts Options) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	return Resize(src, opts), nil
}

// SaveJPEG saves the resized image as JPEG.
func SaveJPEG(img image.Image, w io.Writer, quality int) error {
	if quality <= 0 || quality > 100 {
		quality = 85
	}
	return jpeg.Encode(w, img, &jpeg.Options{Quality: quality})
}

// SavePNG saves the resized image as PNG.
func SavePNG(img image.Image, w io.Writer) error {
	return png.Encode(w, img)
}
