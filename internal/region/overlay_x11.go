package region

import (
	"context"
	"fmt"
	"image"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/nickheyer/discoshot/internal/detect"
)

// X11Overlay implements RegionSelector using an X11 override-redirect window.
type X11Overlay struct{}

func (x *X11Overlay) SelectRegion(ctx context.Context, outputs []detect.OutputInfo) (image.Rectangle, error) {
	conn, err := xgb.NewConn()
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("x11 connect: %w", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	screen := setup.DefaultScreen(conn)

	width := screen.WidthInPixels
	height := screen.HeightInPixels

	// Find a 32-bit ARGB visual for transparency
	visual, depth, err := findARGBVisual(screen)
	if err != nil {
		// Fallback to screen's root visual (no transparency)
		visual = screen.RootVisual
		depth = screen.RootDepth
	}

	// Create a colormap for the visual
	colormap, err := xproto.NewColormapId(conn)
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("new colormap id: %w", err)
	}
	xproto.CreateColormap(conn, xproto.ColormapAllocNone, colormap, screen.Root, visual)

	// Create override-redirect fullscreen window
	wid, err := xproto.NewWindowId(conn)
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("new window id: %w", err)
	}

	mask := uint32(
		xproto.CwBackPixel |
			xproto.CwBorderPixel |
			xproto.CwOverrideRedirect |
			xproto.CwEventMask |
			xproto.CwColormap,
	)
	values := []uint32{
		0x80000000, // background: semi-transparent black
		0,
		1, // override-redirect
		xproto.EventMaskPointerMotion |
			xproto.EventMaskButtonPress |
			xproto.EventMaskButtonRelease |
			xproto.EventMaskKeyPress |
			xproto.EventMaskExposure,
		uint32(colormap),
	}

	xproto.CreateWindow(conn, depth, wid, screen.Root,
		0, 0, width, height,
		0, xproto.WindowClassInputOutput, visual, mask, values)

	// Map and raise
	xproto.MapWindow(conn, wid)
	xproto.ConfigureWindow(conn, wid,
		xproto.ConfigWindowStackMode, []uint32{xproto.StackModeAbove})

	// Grab pointer and keyboard
	xproto.GrabPointer(conn, true, wid,
		xproto.EventMaskPointerMotion|xproto.EventMaskButtonPress|xproto.EventMaskButtonRelease,
		xproto.GrabModeAsync, xproto.GrabModeAsync, wid, 0, xproto.TimeCurrentTime)
	xproto.GrabKeyboard(conn, true, wid, xproto.TimeCurrentTime,
		xproto.GrabModeAsync, xproto.GrabModeAsync)

	// Create GC for drawing
	gc, err := xproto.NewGcontextId(conn)
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("new gc id: %w", err)
	}
	xproto.CreateGC(conn, gc, xproto.Drawable(wid), 0, nil)

	state := &SelectionState{}

	// Create pixmap for double-buffering
	pixmap, _ := xproto.NewPixmapId(conn)
	xproto.CreatePixmap(conn, depth, pixmap, xproto.Drawable(wid), width, height)

	redraw := func() {
		// Clear pixmap
		xproto.ChangeGC(conn, gc, xproto.GcForeground, []uint32{0x80000000})
		xproto.PolyFillRectangle(conn, xproto.Drawable(pixmap), gc,
			[]xproto.Rectangle{{X: 0, Y: 0, Width: width, Height: height}})

		if state.Active {
			sel := state.Rect()

			// Clear the selection area
			xproto.ChangeGC(conn, gc, xproto.GcForeground, []uint32{0x00000000})
			xproto.PolyFillRectangle(conn, xproto.Drawable(pixmap), gc,
				[]xproto.Rectangle{{
					X: int16(sel.Min.X), Y: int16(sel.Min.Y),
					Width: uint16(sel.Dx()), Height: uint16(sel.Dy()),
				}})

			// Draw border
			xproto.ChangeGC(conn, gc, xproto.GcForeground, []uint32{0xFF6495ED})
			drawX11RectBorder(conn, xproto.Drawable(pixmap), gc, sel, 2)
		}

		// Draw crosshair
		xproto.ChangeGC(conn, gc, xproto.GcForeground, []uint32{0xC8FFFFFF})
		xproto.PolyFillRectangle(conn, xproto.Drawable(pixmap), gc,
			[]xproto.Rectangle{
				{X: 0, Y: int16(state.Current.Y), Width: width, Height: 1},
				{X: int16(state.Current.X), Y: 0, Width: 1, Height: height},
			})

		// Copy to window
		xproto.CopyArea(conn, xproto.Drawable(pixmap), xproto.Drawable(wid), gc,
			0, 0, 0, 0, width, height)
	}

	redraw()

	// Event loop
	for {
		select {
		case <-ctx.Done():
			return image.Rectangle{}, ctx.Err()
		default:
		}

		ev, err := conn.WaitForEvent()
		if err != nil {
			continue
		}
		if ev == nil {
			return image.Rectangle{}, fmt.Errorf("x11 connection closed")
		}

		switch e := ev.(type) {
		case xproto.MotionNotifyEvent:
			state.Current.X = int(e.EventX)
			state.Current.Y = int(e.EventY)
			redraw()

		case xproto.ButtonPressEvent:
			if e.Detail == 1 { // left button
				state.Active = true
				state.Start.X = int(e.EventX)
				state.Start.Y = int(e.EventY)
				state.Current = state.Start
			}

		case xproto.ButtonReleaseEvent:
			if e.Detail == 1 && state.Active {
				state.Active = false
				state.Current.X = int(e.EventX)
				state.Current.Y = int(e.EventY)
				rect := state.Rect()
				if rect.Dx() > 1 && rect.Dy() > 1 {
					return rect, nil
				}
			}

		case xproto.KeyPressEvent:
			// Escape key (keycode 9 on most X11 systems)
			if e.Detail == 9 {
				return image.Rectangle{}, nil
			}

		case xproto.ExposeEvent:
			redraw()
		}
	}
}

func (x *X11Overlay) Close() error {
	return nil
}

// findARGBVisual searches for a 32-bit ARGB visual.
func findARGBVisual(screen *xproto.ScreenInfo) (xproto.Visualid, byte, error) {
	for _, depth := range screen.AllowedDepths {
		if depth.Depth != 32 {
			continue
		}
		for _, vis := range depth.Visuals {
			if vis.Class == xproto.VisualClassTrueColor &&
				vis.RedMask == 0xFF0000 &&
				vis.GreenMask == 0x00FF00 &&
				vis.BlueMask == 0x0000FF {
				return vis.VisualId, 32, nil
			}
		}
	}
	return 0, 0, fmt.Errorf("no 32-bit ARGB visual found")
}

func drawX11RectBorder(conn *xgb.Conn, drawable xproto.Drawable, gc xproto.Gcontext,
	rect image.Rectangle, thickness int) {
	t := int16(thickness)
	w := uint16(rect.Dx())
	h := uint16(rect.Dy())
	x := int16(rect.Min.X)
	y := int16(rect.Min.Y)

	rects := []xproto.Rectangle{
		{X: x, Y: y, Width: w, Height: uint16(t)},                      // top
		{X: x, Y: y + int16(h) - t, Width: w, Height: uint16(t)},      // bottom
		{X: x, Y: y, Width: uint16(t), Height: h},                      // left
		{X: x + int16(w) - t, Y: y, Width: uint16(t), Height: h},       // right
	}
	xproto.PolyFillRectangle(conn, drawable, gc, rects)
}
