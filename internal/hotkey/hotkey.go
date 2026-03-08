package hotkey

import "github.com/nickheyer/discoshot/internal/detect"

// Action represents a hotkey action.
type Action string

const (
	ActionScreenshot      Action = "screenshot"
	ActionRegionCapture   Action = "region"
	ActionWindowCapture   Action = "window"
	ActionRecordScreen    Action = "record"
	ActionRecordRegion    Action = "record_region"
)

// Binding maps a key combination to an action.
type Binding struct {
	Key       string // e.g. "Print", "P"
	Modifiers []string // e.g. "Super", "Ctrl", "Shift"
	Action    Action
}

// DefaultBindings returns the default hotkey configuration.
func DefaultBindings() []Binding {
	return []Binding{
		{Key: "Print", Action: ActionScreenshot},
		{Key: "Print", Modifiers: []string{"Shift"}, Action: ActionRegionCapture},
		{Key: "Print", Modifiers: []string{"Alt"}, Action: ActionWindowCapture},
		{Key: "Print", Modifiers: []string{"Super"}, Action: ActionRecordScreen},
		{Key: "Print", Modifiers: []string{"Super", "Shift"}, Action: ActionRecordRegion},
	}
}

// Manager handles global hotkey registration and events.
type Manager interface {
	// Register registers all hotkey bindings.
	Register(bindings []Binding) error

	// Events returns a channel of triggered actions.
	Events() <-chan Action

	// Close unregisters hotkeys and releases resources.
	Close() error
}

// NewManager creates the appropriate hotkey manager for the environment.
func NewManager(env *detect.Environment) Manager {
	if env.Session == detect.SessionWayland && env.HasPortalShortcuts {
		return &PortalManager{}
	}
	if env.Session == detect.SessionX11 {
		return &X11Manager{}
	}
	// Fallback: try X11 via XWayland
	return &X11Manager{}
}
