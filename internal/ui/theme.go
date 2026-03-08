package ui

import (
	"image/color"
	"os"
	"strings"
)

// Theme holds the UI color palette.
type Theme struct {
	Background  color.NRGBA
	Surface     color.NRGBA
	OnSurface   color.NRGBA
	Primary     color.NRGBA
	OnPrimary   color.NRGBA
	Danger      color.NRGBA
	OnDanger    color.NRGBA
	Border      color.NRGBA
	TextPrimary color.NRGBA
	TextMuted   color.NRGBA
}

// DarkTheme returns the dark color scheme.
func DarkTheme() *Theme {
	return &Theme{
		Background:  color.NRGBA{R: 30, G: 30, B: 30, A: 255},
		Surface:     color.NRGBA{R: 45, G: 45, B: 45, A: 255},
		OnSurface:   color.NRGBA{R: 220, G: 220, B: 220, A: 255},
		Primary:     color.NRGBA{R: 100, G: 149, B: 237, A: 255},
		OnPrimary:   color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		Danger:      color.NRGBA{R: 220, G: 50, B: 50, A: 255},
		OnDanger:    color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		Border:      color.NRGBA{R: 70, G: 70, B: 70, A: 255},
		TextPrimary: color.NRGBA{R: 240, G: 240, B: 240, A: 255},
		TextMuted:   color.NRGBA{R: 150, G: 150, B: 150, A: 255},
	}
}

// LightTheme returns the light color scheme.
func LightTheme() *Theme {
	return &Theme{
		Background:  color.NRGBA{R: 245, G: 245, B: 245, A: 255},
		Surface:     color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		OnSurface:   color.NRGBA{R: 30, G: 30, B: 30, A: 255},
		Primary:     color.NRGBA{R: 65, G: 105, B: 225, A: 255},
		OnPrimary:   color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		Danger:      color.NRGBA{R: 200, G: 40, B: 40, A: 255},
		OnDanger:    color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		Border:      color.NRGBA{R: 200, G: 200, B: 200, A: 255},
		TextPrimary: color.NRGBA{R: 20, G: 20, B: 20, A: 255},
		TextMuted:   color.NRGBA{R: 120, G: 120, B: 120, A: 255},
	}
}

// DetectTheme returns dark or light theme based on the desktop environment.
func DetectTheme() *Theme {
	// Check GTK theme name
	gtkTheme := os.Getenv("GTK_THEME")
	if strings.Contains(strings.ToLower(gtkTheme), "dark") {
		return DarkTheme()
	}

	// Check color scheme preference
	colorScheme := os.Getenv("COLORFGBG")
	if colorScheme != "" {
		parts := strings.Split(colorScheme, ";")
		if len(parts) >= 2 {
			// Light foreground on dark background
			if parts[len(parts)-1] == "0" {
				return DarkTheme()
			}
		}
	}

	// Default to dark theme (more common on Linux)
	return DarkTheme()
}
