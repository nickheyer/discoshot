package encode

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"io"

	"github.com/nickheyer/discoshot/pkg/frame"
)

// GIFEncoder encodes a sequence of frames as an animated GIF.
type GIFEncoder struct {
	Delay   int // centiseconds between frames (default 3 = ~33fps)
	Dither  bool
	images  []*image.Paletted
	delays  []int
}

func (e *GIFEncoder) Name() string     { return "Animated GIF" }
func (e *GIFEncoder) Extension() string { return ".gif" }

// AddFrame adds a frame to the GIF sequence.
func (e *GIFEncoder) AddFrame(f *frame.Frame) {
	img := f.ToRGBA()
	bounds := img.Bounds()
	pal := palette.Plan9
	paletted := image.NewPaletted(bounds, pal)

	if e.Dither {
		floydSteinbergDither(paletted, img, pal)
	} else {
		draw.Draw(paletted, bounds, img, bounds.Min, draw.Src)
	}

	delay := e.Delay
	if delay == 0 {
		delay = 3 // ~33fps
	}

	e.images = append(e.images, paletted)
	e.delays = append(e.delays, delay)
}

// Encode writes the accumulated frames as an animated GIF.
func (e *GIFEncoder) Encode(w io.Writer) error {
	g := &gif.GIF{
		Image:     e.images,
		Delay:     e.delays,
		LoopCount: 0, // infinite loop
	}
	return gif.EncodeAll(w, g)
}

// EncodeFrame implements ImageEncoder for single-frame GIF.
func (e *GIFEncoder) EncodeFrame(w io.Writer, f *frame.Frame) error {
	img := f.ToRGBA()
	return gif.Encode(w, img, &gif.Options{
		NumColors: 256,
	})
}

// floydSteinbergDither applies Floyd-Steinberg dithering to produce
// a paletted image from a full-color source.
func floydSteinbergDither(dst *image.Paletted, src *image.RGBA, pal color.Palette) {
	bounds := src.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	// Work with float errors for each channel
	type errPixel struct{ r, g, b float64 }
	errors := make([][]errPixel, h)
	for i := range errors {
		errors[i] = make([]errPixel, w)
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.RGBAAt(x+bounds.Min.X, y+bounds.Min.Y)
			r := float64(c.R) + errors[y][x].r
			g := float64(c.G) + errors[y][x].g
			b := float64(c.B) + errors[y][x].b

			// Clamp
			r = clamp(r, 0, 255)
			g = clamp(g, 0, 255)
			b = clamp(b, 0, 255)

			// Find closest palette color
			idx := pal.Index(color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255})
			dst.SetColorIndex(x+bounds.Min.X, y+bounds.Min.Y, uint8(idx))

			// Get actual palette color
			pr, pg, pb, _ := pal[idx].RGBA()

			// Quantization error
			er := r - float64(pr>>8)
			eg := g - float64(pg>>8)
			eb := b - float64(pb>>8)

			// Distribute error
			distribute := func(dx, dy int, factor float64) {
				nx, ny := x+dx, y+dy
				if nx >= 0 && nx < w && ny >= 0 && ny < h {
					errors[ny][nx].r += er * factor
					errors[ny][nx].g += eg * factor
					errors[ny][nx].b += eb * factor
				}
			}

			distribute(1, 0, 7.0/16)
			distribute(-1, 1, 3.0/16)
			distribute(0, 1, 5.0/16)
			distribute(1, 1, 1.0/16)
		}
	}
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
