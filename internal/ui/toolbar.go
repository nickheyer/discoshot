package ui

// Annotation tool types for Phase 6.

// ToolType represents an annotation tool.
type ToolType int

const (
	ToolNone ToolType = iota
	ToolRectangle
	ToolArrow
	ToolText
	ToolFreehand
	ToolBlur
)

func (t ToolType) String() string {
	switch t {
	case ToolRectangle:
		return "Rectangle"
	case ToolArrow:
		return "Arrow"
	case ToolText:
		return "Text"
	case ToolFreehand:
		return "Freehand"
	case ToolBlur:
		return "Blur"
	default:
		return "None"
	}
}

// Annotation represents a drawn annotation on the captured image.
type Annotation struct {
	Tool   ToolType
	Points []struct{ X, Y int }
	Color  [4]byte // RGBA
	Width  int
	Text   string
}
