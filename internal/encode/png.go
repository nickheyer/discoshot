package encode

import (
	"image/png"
	"io"

	"github.com/nickheyer/discoshot/pkg/frame"
)

// PNGEncoder encodes frames as PNG images.
type PNGEncoder struct{}

func (e *PNGEncoder) Name() string      { return "PNG" }
func (e *PNGEncoder) Extension() string  { return ".png" }

func (e *PNGEncoder) Encode(w io.Writer, f *frame.Frame) error {
	img := f.ToRGBA()
	return png.Encode(w, img)
}
