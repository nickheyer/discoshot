package region

import (
	"image"

	"github.com/nickheyer/discoshot/internal/detect"
)

// Point represents a screen coordinate.
type Point struct {
	X, Y int
}

// SelectionState tracks the current region selection state.
type SelectionState struct {
	// Active is true when the user is dragging
	Active bool
	// Start is where the drag began
	Start Point
	// Current is the current cursor position
	Current Point
}

// Rect returns the normalized selection rectangle (positive width/height).
func (s *SelectionState) Rect() image.Rectangle {
	x0, x1 := s.Start.X, s.Current.X
	y0, y1 := s.Start.Y, s.Current.Y
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	return image.Rect(x0, y0, x1, y1)
}

// Width returns the selection width.
func (s *SelectionState) Width() int {
	r := s.Rect()
	return r.Dx()
}

// Height returns the selection height.
func (s *SelectionState) Height() int {
	r := s.Rect()
	return r.Dy()
}

// CombinedBounds computes the bounding rectangle spanning all outputs.
func CombinedBounds(outputs []detect.OutputInfo) image.Rectangle {
	if len(outputs) == 0 {
		return image.Rect(0, 0, 1920, 1080)
	}

	r := image.Rect(
		outputs[0].X, outputs[0].Y,
		outputs[0].X+outputs[0].Width, outputs[0].Y+outputs[0].Height,
	)
	for _, o := range outputs[1:] {
		or := image.Rect(o.X, o.Y, o.X+o.Width, o.Y+o.Height)
		r = r.Union(or)
	}
	return r
}
