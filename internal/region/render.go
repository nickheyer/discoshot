package region

import (
	"fmt"
	"image"
	"image/color"
)

// Colors used for rendering the selection overlay.
var (
	ColorOverlay    = color.RGBA{0, 0, 0, 128}       // semi-transparent black
	ColorCrosshair  = color.RGBA{255, 255, 255, 200}  // white crosshair
	ColorSelection  = color.RGBA{100, 149, 237, 80}   // cornflower blue fill
	ColorBorder     = color.RGBA{100, 149, 237, 255}   // solid blue border
	ColorDimLabel   = color.RGBA{255, 255, 255, 220}   // dimension text
)

// RenderOverlay draws the selection overlay onto an RGBA buffer.
// The buffer has the given width/height/stride. It renders:
// - Dark overlay over the entire screen
// - Crosshair at cursor position
// - Selection rectangle (if dragging)
// - Dimension label (if dragging)
func RenderOverlay(buf []byte, width, height, stride int, state *SelectionState) {
	// Fill with semi-transparent dark overlay
	fillRect(buf, width, height, stride, image.Rect(0, 0, width, height), ColorOverlay)

	if state.Active {
		sel := state.Rect()

		// Clear the selected area (make it transparent to show the screen content)
		fillRect(buf, width, height, stride, sel, color.RGBA{0, 0, 0, 0})

		// Draw selection border
		drawRectBorder(buf, width, height, stride, sel, ColorBorder, 2)

		// Draw dimension label
		label := fmt.Sprintf("%dx%d", sel.Dx(), sel.Dy())
		drawDimensionLabel(buf, width, height, stride, sel, label)
	}

	// Draw crosshair at cursor
	drawCrosshair(buf, width, height, stride, state.Current.X, state.Current.Y)
}

// fillRect fills a rectangle with a color (BGRA format for Wayland shm).
func fillRect(buf []byte, bufW, bufH, stride int, rect image.Rectangle, c color.RGBA) {
	rect = rect.Intersect(image.Rect(0, 0, bufW, bufH))
	if rect.Empty() {
		return
	}

	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			off := y*stride + x*4
			if off+3 >= len(buf) {
				continue
			}
			// ARGB8888 format (Wayland shm) — actually stored as BGRA in little-endian
			buf[off+0] = c.B
			buf[off+1] = c.G
			buf[off+2] = c.R
			buf[off+3] = c.A
		}
	}
}

// drawRectBorder draws a rectangular border.
func drawRectBorder(buf []byte, bufW, bufH, stride int, rect image.Rectangle, c color.RGBA, thickness int) {
	// Top edge
	fillRect(buf, bufW, bufH, stride,
		image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+thickness), c)
	// Bottom edge
	fillRect(buf, bufW, bufH, stride,
		image.Rect(rect.Min.X, rect.Max.Y-thickness, rect.Max.X, rect.Max.Y), c)
	// Left edge
	fillRect(buf, bufW, bufH, stride,
		image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X+thickness, rect.Max.Y), c)
	// Right edge
	fillRect(buf, bufW, bufH, stride,
		image.Rect(rect.Max.X-thickness, rect.Min.Y, rect.Max.X, rect.Max.Y), c)
}

// drawCrosshair draws a thin crosshair at the given position.
func drawCrosshair(buf []byte, bufW, bufH, stride int, x, y int) {
	c := ColorCrosshair
	// Horizontal line
	for px := 0; px < bufW; px++ {
		if px >= x-1 && px <= x+1 {
			continue // gap at cursor position
		}
		off := y*stride + px*4
		if off+3 >= len(buf) && off >= 0 {
			continue
		}
		if off >= 0 && off+3 < len(buf) {
			buf[off+0] = c.B
			buf[off+1] = c.G
			buf[off+2] = c.R
			buf[off+3] = c.A
		}
	}
	// Vertical line
	for py := 0; py < bufH; py++ {
		if py >= y-1 && py <= y+1 {
			continue
		}
		off := py*stride + x*4
		if off >= 0 && off+3 < len(buf) {
			buf[off+0] = c.B
			buf[off+1] = c.G
			buf[off+2] = c.R
			buf[off+3] = c.A
		}
	}
}

// drawDimensionLabel renders a simple dimension label near the selection.
// Uses a minimal bitmap font approach — renders digit pixels directly.
func drawDimensionLabel(buf []byte, bufW, bufH, stride int, sel image.Rectangle, label string) {
	// Position the label below the selection, centered
	charW, charH := 6, 10
	labelW := len(label) * charW
	lx := sel.Min.X + (sel.Dx()-labelW)/2
	ly := sel.Max.Y + 4

	if ly+charH >= bufH {
		ly = sel.Min.Y - charH - 4 // above if no room below
	}
	if lx < 0 {
		lx = 0
	}

	// Draw background for label
	padding := 3
	bgRect := image.Rect(lx-padding, ly-padding, lx+labelW+padding, ly+charH+padding)
	fillRect(buf, bufW, bufH, stride, bgRect, color.RGBA{0, 0, 0, 180})

	// Draw each character using mini font
	for i, ch := range label {
		drawChar(buf, bufW, bufH, stride, lx+i*charW, ly, byte(ch), ColorDimLabel)
	}
}

// Mini 5x7 bitmap font for digits and 'x'
var miniFont = map[byte][7]uint8{
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x08, 0x1F},
	'3': {0x0E, 0x11, 0x01, 0x06, 0x01, 0x11, 0x0E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'x': {0x00, 0x11, 0x0A, 0x04, 0x0A, 0x11, 0x00},
}

func drawChar(buf []byte, bufW, bufH, stride int, x, y int, ch byte, c color.RGBA) {
	glyph, ok := miniFont[ch]
	if !ok {
		return
	}
	for row := 0; row < 7; row++ {
		for col := 0; col < 5; col++ {
			if glyph[row]&(1<<(4-col)) != 0 {
				px := x + col
				py := y + row
				if px >= 0 && px < bufW && py >= 0 && py < bufH {
					off := py*stride + px*4
					if off+3 < len(buf) {
						buf[off+0] = c.B
						buf[off+1] = c.G
						buf[off+2] = c.R
						buf[off+3] = c.A
					}
				}
			}
		}
	}
}
