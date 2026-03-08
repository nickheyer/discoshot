package capture

import (
	"context"
	"image"

	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// Capturer is the interface implemented by each screenshot backend.
type Capturer interface {
	// Name returns a human-readable name for this backend.
	Name() string

	// Available reports whether this backend can function in the given environment.
	Available(env *detect.Environment) bool

	// CaptureFullScreen captures the entire output.
	CaptureFullScreen(ctx context.Context, output *detect.OutputInfo) (*frame.Frame, error)

	// CaptureRegion captures a rectangular region of the screen.
	CaptureRegion(ctx context.Context, region image.Rectangle) (*frame.Frame, error)

	// CaptureWindow captures the currently focused window.
	CaptureWindow(ctx context.Context) (*frame.Frame, error)

	// Close releases any resources held by this backend.
	Close() error
}
