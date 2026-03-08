package ui

import (
	"image"
	"image/color"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Action represents a user-triggered action from the main window.
type Action string

const (
	ActionScreenshot   Action = "screenshot"
	ActionRegion       Action = "region"
	ActionWindow       Action = "window"
	ActionRecord       Action = "record"
	ActionRecordRegion Action = "record_region"
	ActionSettings     Action = "settings"
	ActionQuit         Action = "quit"
	ActionShowWindow   Action = "show_window"
)

// mainWindow holds widget state for the primary application window.
type mainWindow struct {
	actions chan<- Action
	th      *material.Theme
	at      *Theme

	screenshotBtn   widget.Clickable
	regionBtn       widget.Clickable
	windowBtn       widget.Clickable
	recordBtn       widget.Clickable
	recordRegionBtn widget.Clickable
	settingsBtn     widget.Clickable
	quitBtn         widget.Clickable
}

// ShowMainWindow launches the main window in a goroutine. It does not block.
func ShowMainWindow(actions chan<- Action) {
	w := &mainWindow{
		actions: actions,
		th:      material.NewTheme(),
		at:      DetectTheme(),
	}
	w.th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	go w.run()
}

// RunMainWindow launches the main window and blocks on app.Main().
func RunMainWindow(actions chan<- Action) {
	ShowMainWindow(actions)
	app.Main()
}

func (w *mainWindow) run() {
	win := new(app.Window)
	win.Option(
		app.Title("discoshot"),
		app.Size(unit.Dp(340), unit.Dp(440)),
		app.MinSize(unit.Dp(280), unit.Dp(380)),
	)

	var ops op.Ops

	for {
		switch e := win.Event().(type) {
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			w.update(gtx)
			w.layout(gtx)
			e.Frame(gtx.Ops)

		case app.DestroyEvent:
			// Window closed — app continues running via tray/hotkeys.
			return
		}
	}
}

func (w *mainWindow) send(a Action) {
	select {
	case w.actions <- a:
	default:
	}
}

func (w *mainWindow) update(gtx layout.Context) {
	type binding struct {
		btn    *widget.Clickable
		action Action
	}
	for _, b := range []binding{
		{&w.screenshotBtn, ActionScreenshot},
		{&w.regionBtn, ActionRegion},
		{&w.windowBtn, ActionWindow},
		{&w.recordBtn, ActionRecord},
		{&w.recordRegionBtn, ActionRecordRegion},
		{&w.settingsBtn, ActionSettings},
		{&w.quitBtn, ActionQuit},
	} {
		if b.btn.Clicked(gtx) {
			w.send(b.action)
		}
	}
}

func (w *mainWindow) layout(gtx layout.Context) layout.Dimensions {
	paint.FillShape(gtx.Ops, w.at.Background,
		clip.Rect{Max: gtx.Constraints.Max}.Op())

	return layout.Inset{
		Top: unit.Dp(24), Bottom: unit.Dp(20),
		Left: unit.Dp(24), Right: unit.Dp(24),
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				title := material.H5(w.th, "discoshot")
				title.Color = w.at.TextPrimary
				title.Alignment = text.Middle
				title.Font.Weight = font.Bold
				return title.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				sub := material.Body2(w.th, "Screen capture for Linux")
				sub.Color = w.at.TextMuted
				sub.Alignment = text.Middle
				return sub.Layout(gtx)
			}),

			layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),

			// Screenshot section
			layout.Rigid(w.sectionLabel("SCREENSHOT")),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(w.actionRow(&w.screenshotBtn, "Full Screen", w.at.Primary)),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
			layout.Rigid(w.actionRow(&w.regionBtn, "Region", w.at.Primary)),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
			layout.Rigid(w.actionRow(&w.windowBtn, "Window", w.at.Primary)),

			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),

			// Recording section
			layout.Rigid(w.sectionLabel("RECORDING")),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(w.actionRow(&w.recordBtn, "Record Screen", w.at.Danger)),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
			layout.Rigid(w.actionRow(&w.recordRegionBtn, "Record Region", w.at.Danger)),

			layout.Flexed(1, layout.Spacer{}.Layout),

			// Bottom bar
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Spacing: layout.SpaceBetween}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(w.th, &w.settingsBtn, "Settings")
						btn.Background = w.at.Surface
						btn.Color = w.at.OnSurface
						return btn.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(w.th, &w.quitBtn, "Quit")
						btn.Background = w.at.Surface
						btn.Color = w.at.TextMuted
						return btn.Layout(gtx)
					}),
				)
			}),
		)
	})
}

func (w *mainWindow) sectionLabel(label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := material.Caption(w.th, label)
		l.Color = w.at.TextMuted
		l.Font.Weight = font.Bold
		return l.Layout(gtx)
	}
}

func (w *mainWindow) actionRow(btn *widget.Clickable, label string, accent color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			// Record content into a macro so we can draw the background first.
			macro := op.Record(gtx.Ops)
			dims := layout.Inset{
				Top: unit.Dp(12), Bottom: unit.Dp(12),
				Left: unit.Dp(14), Right: unit.Dp(14),
			}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						sz := gtx.Dp(8)
						defer clip.Ellipse{Max: image.Pt(sz, sz)}.Push(gtx.Ops).Pop()
						paint.ColorOp{Color: accent}.Add(gtx.Ops)
						paint.PaintOp{}.Add(gtx.Ops)
						return layout.Dimensions{Size: image.Pt(sz, sz)}
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body1(w.th, label)
						l.Color = w.at.TextPrimary
						return l.Layout(gtx)
					}),
				)
			})
			call := macro.Stop()

			// Ensure the row spans full width.
			if dims.Size.X < gtx.Constraints.Max.X {
				dims.Size.X = gtx.Constraints.Max.X
			}

			// Draw rounded background behind the content.
			rr := gtx.Dp(6)
			bgColor := w.at.Surface
			if btn.Hovered() {
				bgColor = adjustBrightness(bgColor, 15)
			}
			rrect := clip.RRect{
				Rect: image.Rectangle{Max: dims.Size},
				SE:   rr, SW: rr, NE: rr, NW: rr,
			}
			paint.FillShape(gtx.Ops, bgColor, rrect.Op(gtx.Ops))

			// Replay content on top of background.
			call.Add(gtx.Ops)

			return dims
		})
	}
}

// adjustBrightness shifts RGB channels by delta (positive = brighter).
// Automatically inverts direction for light surfaces.
func adjustBrightness(c color.NRGBA, delta int) color.NRGBA {
	avg := (int(c.R) + int(c.G) + int(c.B)) / 3
	if avg > 128 {
		delta = -delta
	}
	return color.NRGBA{
		R: uint8(max(0, min(255, int(c.R)+delta))),
		G: uint8(max(0, min(255, int(c.G)+delta))),
		B: uint8(max(0, min(255, int(c.B)+delta))),
		A: c.A,
	}
}
