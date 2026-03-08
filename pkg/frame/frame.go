package frame

import (
	"fmt"
	"image"
	"image/color"
)

// PixelFormat describes the pixel layout of a frame buffer.
type PixelFormat int

const (
	FormatRGBA PixelFormat = iota
	FormatBGRA
	FormatARGB
	FormatXRGB // like ARGB but alpha is unused (0xFF)
	FormatRGB
)

func (f PixelFormat) String() string {
	switch f {
	case FormatRGBA:
		return "RGBA"
	case FormatBGRA:
		return "BGRA"
	case FormatARGB:
		return "ARGB"
	case FormatXRGB:
		return "XRGB"
	case FormatRGB:
		return "RGB"
	default:
		return fmt.Sprintf("PixelFormat(%d)", int(f))
	}
}

// BytesPerPixel returns the number of bytes per pixel for this format.
func (f PixelFormat) BytesPerPixel() int {
	if f == FormatRGB {
		return 3
	}
	return 4
}

// Frame holds a captured image in raw pixel format.
type Frame struct {
	// Pix holds the raw pixel data.
	Pix []byte
	// Width in pixels.
	Width int
	// Height in pixels.
	Height int
	// Stride is the number of bytes per row.
	Stride int
	// Format describes the pixel layout.
	Format PixelFormat
}

// Bounds returns the frame dimensions as an image.Rectangle.
func (f *Frame) Bounds() image.Rectangle {
	return image.Rect(0, 0, f.Width, f.Height)
}

// ToRGBA converts the frame to *image.RGBA. If the frame is already RGBA,
// the data is copied directly. Otherwise pixel conversion is performed.
func (f *Frame) ToRGBA() *image.RGBA {
	img := image.NewRGBA(f.Bounds())

	switch f.Format {
	case FormatRGBA:
		copy(img.Pix, f.Pix)

	case FormatBGRA:
		convertBGRAToRGBA(f.Pix, img.Pix, f.Width, f.Height, f.Stride)

	case FormatARGB:
		for y := 0; y < f.Height; y++ {
			srcOff := y * f.Stride
			dstOff := y * img.Stride
			for x := 0; x < f.Width; x++ {
				a := f.Pix[srcOff+0]
				r := f.Pix[srcOff+1]
				g := f.Pix[srcOff+2]
				b := f.Pix[srcOff+3]
				img.Pix[dstOff+0] = r
				img.Pix[dstOff+1] = g
				img.Pix[dstOff+2] = b
				img.Pix[dstOff+3] = a
				srcOff += 4
				dstOff += 4
			}
		}

	case FormatXRGB:
		for y := 0; y < f.Height; y++ {
			srcOff := y * f.Stride
			dstOff := y * img.Stride
			for x := 0; x < f.Width; x++ {
				r := f.Pix[srcOff+1]
				g := f.Pix[srcOff+2]
				b := f.Pix[srcOff+3]
				img.Pix[dstOff+0] = r
				img.Pix[dstOff+1] = g
				img.Pix[dstOff+2] = b
				img.Pix[dstOff+3] = 0xFF
				srcOff += 4
				dstOff += 4
			}
		}

	case FormatRGB:
		for y := 0; y < f.Height; y++ {
			srcOff := y * f.Stride
			dstOff := y * img.Stride
			for x := 0; x < f.Width; x++ {
				img.Pix[dstOff+0] = f.Pix[srcOff+0]
				img.Pix[dstOff+1] = f.Pix[srcOff+1]
				img.Pix[dstOff+2] = f.Pix[srcOff+2]
				img.Pix[dstOff+3] = 0xFF
				srcOff += 3
				dstOff += 4
			}
		}
	}

	return img
}

// ToNRGBA converts the frame to an *image.NRGBA.
func (f *Frame) ToNRGBA() *image.NRGBA {
	rgba := f.ToRGBA()
	nrgba := image.NewNRGBA(f.Bounds())
	for y := 0; y < f.Height; y++ {
		for x := 0; x < f.Width; x++ {
			c := rgba.RGBAAt(x, y)
			nrgba.SetNRGBA(x, y, color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A})
		}
	}
	return nrgba
}

// convertBGRAToRGBA swaps B and R channels in-place-style copy.
func convertBGRAToRGBA(src, dst []byte, width, height, srcStride int) {
	dstStride := width * 4
	for y := 0; y < height; y++ {
		srcRow := src[y*srcStride:]
		dstRow := dst[y*dstStride:]
		for x := 0; x < width; x++ {
			off := x * 4
			dstRow[off+0] = srcRow[off+2] // R <- B
			dstRow[off+1] = srcRow[off+1] // G
			dstRow[off+2] = srcRow[off+0] // B <- R
			dstRow[off+3] = srcRow[off+3] // A
		}
	}
}
