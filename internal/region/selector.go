package region

import (
	"context"
	"image"

	"github.com/nickheyer/discoshot/internal/detect"
)

// RegionSelector allows the user to select a rectangular region of the screen.
type RegionSelector interface {
	// SelectRegion shows a fullscreen overlay and returns the selected rectangle.
	// Returns an empty rectangle if the user cancels (e.g. Escape key).
	SelectRegion(ctx context.Context, outputs []detect.OutputInfo) (image.Rectangle, error)

	// Close releases resources.
	Close() error
}

// NewSelector creates the appropriate RegionSelector for the current session.
func NewSelector(env *detect.Environment) RegionSelector {
	if env.Session == detect.SessionWayland && env.HasLayerShell {
		return &WaylandOverlay{}
	}
	if env.Session == detect.SessionX11 {
		return &X11Overlay{}
	}
	// Fallback: try X11 overlay (XWayland might work)
	return &X11Overlay{}
}
