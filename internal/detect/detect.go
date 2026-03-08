package detect

import (
	"log"
	"os"
	"strings"
)

// Detect probes the current environment and returns a complete Environment.
func Detect() *Environment {
	env := &Environment{}

	env.Session = detectSessionType()
	if env.Session == SessionWayland {
		env.Compositor = detectCompositor()
		probeWaylandProtocols(env)
		env.Outputs = enumerateWaylandOutputs()
	} else if env.Session == SessionX11 {
		env.Outputs = enumerateX11Outputs()
	}

	probePortals(env)

	return env
}

func detectSessionType() SessionType {
	// XDG_SESSION_TYPE is the most reliable indicator
	st := strings.ToLower(os.Getenv("XDG_SESSION_TYPE"))
	switch st {
	case "wayland":
		return SessionWayland
	case "x11":
		return SessionX11
	}

	// Fallback: check for WAYLAND_DISPLAY
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return SessionWayland
	}

	// Fallback: check for DISPLAY (X11)
	if os.Getenv("DISPLAY") != "" {
		return SessionX11
	}

	log.Println("detect: could not determine session type")
	return SessionUnknown
}

func detectCompositor() Compositor {
	// Check well-known environment variables
	if os.Getenv("SWAYSOCK") != "" {
		return CompositorSway
	}
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		return CompositorHyprland
	}
	if os.Getenv("COSMIC_SESSION_SOCK") != "" {
		return CompositorCOSMIC
	}

	// XDG_CURRENT_DESKTOP is set by most compositors
	desktop := strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP"))
	switch {
	case strings.Contains(desktop, "gnome"):
		return CompositorGNOME
	case strings.Contains(desktop, "kde") || strings.Contains(desktop, "plasma"):
		return CompositorKDE
	case strings.Contains(desktop, "sway"):
		return CompositorSway
	case strings.Contains(desktop, "hyprland"):
		return CompositorHyprland
	case strings.Contains(desktop, "cosmic"):
		return CompositorCOSMIC
	case strings.Contains(desktop, "wayfire"):
		return CompositorWayfire
	case strings.Contains(desktop, "river"):
		return CompositorRiver
	case strings.Contains(desktop, "labwc"):
		return CompositorLabwc
	}

	return CompositorUnknown
}
