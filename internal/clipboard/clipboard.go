package clipboard

import "github.com/nickheyer/discoshot/internal/detect"

// Clipboard provides copy/paste operations for image data.
type Clipboard interface {
	// CopyImage copies PNG-encoded image data to the clipboard.
	CopyImage(pngData []byte) error

	// CopyText copies text to the clipboard.
	CopyText(text string) error

	// Close releases clipboard resources.
	Close() error
}

// New creates the appropriate Clipboard for the current environment.
func New(env *detect.Environment) Clipboard {
	if env.Session == detect.SessionWayland {
		return &WaylandClipboard{}
	}
	return &X11Clipboard{}
}
