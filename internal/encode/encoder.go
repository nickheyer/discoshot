package encode

import (
	"io"

	"github.com/nickheyer/discoshot/pkg/frame"
)

// ImageEncoder encodes a single frame to an image format.
type ImageEncoder interface {
	// Name returns the format name (e.g. "PNG", "JPEG").
	Name() string

	// Extension returns the file extension including dot (e.g. ".png").
	Extension() string

	// Encode writes the frame to w in this format.
	Encode(w io.Writer, f *frame.Frame) error
}

// VideoEncoder encodes a stream of frames to a video format.
type VideoEncoder interface {
	// Name returns the format name (e.g. "H.264 MP4").
	Name() string

	// Extension returns the file extension including dot (e.g. ".mp4").
	Extension() string

	// Start initializes the encoder for the given dimensions and frame rate.
	Start(w io.Writer, width, height, fps int) error

	// WriteFrame encodes a single frame.
	WriteFrame(f *frame.Frame) error

	// Close flushes and finalizes the encoded stream.
	Close() error
}
