package detect

import "fmt"

// SessionType identifies the display server session.
type SessionType int

const (
	SessionUnknown SessionType = iota
	SessionWayland
	SessionX11
)

func (s SessionType) String() string {
	switch s {
	case SessionWayland:
		return "Wayland"
	case SessionX11:
		return "X11"
	default:
		return "Unknown"
	}
}

// Compositor identifies the running Wayland compositor.
type Compositor int

const (
	CompositorUnknown Compositor = iota
	CompositorSway
	CompositorHyprland
	CompositorGNOME // Mutter
	CompositorKDE   // KWin
	CompositorCOSMIC
	CompositorWayfire
	CompositorRiver
	CompositorLabwc
	CompositorOther
)

func (c Compositor) String() string {
	switch c {
	case CompositorSway:
		return "Sway"
	case CompositorHyprland:
		return "Hyprland"
	case CompositorGNOME:
		return "GNOME (Mutter)"
	case CompositorKDE:
		return "KDE (KWin)"
	case CompositorCOSMIC:
		return "COSMIC"
	case CompositorWayfire:
		return "Wayfire"
	case CompositorRiver:
		return "River"
	case CompositorLabwc:
		return "Labwc"
	case CompositorOther:
		return "Other"
	default:
		return "Unknown"
	}
}

// OutputInfo describes a connected display output.
type OutputInfo struct {
	Name   string // e.g. "DP-1", "eDP-1"
	X, Y   int    // position in global coordinate space
	Width  int    // pixel width
	Height int    // pixel height
	Scale  float64
}

func (o OutputInfo) String() string {
	return fmt.Sprintf("%s (%dx%d+%d+%d @%.1fx)", o.Name, o.Width, o.Height, o.X, o.Y, o.Scale)
}

// Environment holds all detected information about the current session.
type Environment struct {
	Session    SessionType
	Compositor Compositor

	// Wayland protocol support
	HasExtImageCopyCapture bool
	HasWlrScreencopy       bool
	HasLayerShell          bool

	// D-Bus portal support
	HasPortalScreenshot bool
	HasPortalScreenCast bool
	HasPortalShortcuts  bool

	// Outputs
	Outputs []OutputInfo
}

// String returns a human-readable summary of the environment.
func (e *Environment) String() string {
	s := fmt.Sprintf("Session: %s\nCompositor: %s\n", e.Session, e.Compositor)
	s += fmt.Sprintf("Protocols:\n")
	s += fmt.Sprintf("  ext-image-copy-capture-v1: %v\n", e.HasExtImageCopyCapture)
	s += fmt.Sprintf("  wlr-screencopy-unstable-v1: %v\n", e.HasWlrScreencopy)
	s += fmt.Sprintf("  zwlr-layer-shell-v1: %v\n", e.HasLayerShell)
	s += fmt.Sprintf("Portals:\n")
	s += fmt.Sprintf("  Screenshot: %v\n", e.HasPortalScreenshot)
	s += fmt.Sprintf("  ScreenCast: %v\n", e.HasPortalScreenCast)
	s += fmt.Sprintf("  GlobalShortcuts: %v\n", e.HasPortalShortcuts)
	s += fmt.Sprintf("Outputs (%d):\n", len(e.Outputs))
	for i, o := range e.Outputs {
		s += fmt.Sprintf("  [%d] %s\n", i, o)
	}
	return s
}
