package encode

import (
	"image/jpeg"
	"io"

	"github.com/nickheyer/discoshot/pkg/frame"
)

// JPEGEncoder encodes frames as JPEG images.
type JPEGEncoder struct {
	Quality int // 1-100, 0 means default (90)
}

func (e *JPEGEncoder) Name() string     { return "JPEG" }
func (e *JPEGEncoder) Extension() string { return ".jpg" }

func (e *JPEGEncoder) Encode(w io.Writer, f *frame.Frame) error {
	img := f.ToRGBA()
	quality := e.Quality
	if quality == 0 {
		quality = 90
	}
	return jpeg.Encode(w, img, &jpeg.Options{Quality: quality})
}
