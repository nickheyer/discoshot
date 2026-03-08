package record

import (
	"context"
	"image"

	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// Recorder is the interface implemented by each recording backend.
type Recorder interface {
	// Name returns a human-readable name for this backend.
	Name() string

	// Available reports whether this backend can function in the given environment.
	Available(env *detect.Environment) bool

	// Start begins recording. Frames are sent on the provided channel.
	// If region is nil, the entire screen is recorded.
	Start(ctx context.Context, region *image.Rectangle, frames chan<- *frame.Frame) error

	// Stop ends recording gracefully.
	Stop() error

	// Close releases resources.
	Close() error
}
