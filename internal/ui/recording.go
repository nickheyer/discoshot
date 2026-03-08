package ui

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// RecordingIndicator shows a floating recording indicator overlay.
type RecordingIndicator struct {
	window    *app.Window
	startTime time.Time
	stopCh    chan struct{}
	stopped   chan struct{}
}

// NewRecordingIndicator creates a recording indicator.
func NewRecordingIndicator() *RecordingIndicator {
	return &RecordingIndicator{
		stopCh:  make(chan struct{}),
		stopped: make(chan struct{}),
	}
}

// Show displays the recording indicator.
func (r *RecordingIndicator) Show() {
	r.startTime = time.Now()

	go func() {
		defer close(r.stopped)

		w := new(app.Window)
		r.window = w
		w.Option(
			app.Title("Recording"),
			app.Size(unit.Dp(200), unit.Dp(50)),
			app.Decorated(false),
		)

		th := material.NewTheme()
		th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))

		var stopBtn widget.Clickable
		var ops op.Ops

		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-r.stopCh:
				w.Perform(system.ActionClose)
				return
			default:
			}

			switch e := w.Event().(type) {
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)

				if stopBtn.Clicked(gtx) {
					select {
					case r.stopCh <- struct{}{}:
					default:
					}
					w.Perform(system.ActionClose)
					return
				}

				r.layoutIndicator(gtx, th, &stopBtn)
				e.Frame(gtx.Ops)

			case app.DestroyEvent:
				return
			}
		}
	}()
}

// StopCh returns a channel that receives when the user clicks Stop.
func (r *RecordingIndicator) StopCh() <-chan struct{} {
	return r.stopCh
}

// Close hides the indicator.
func (r *RecordingIndicator) Close() {
	select {
	case r.stopCh <- struct{}{}:
	default:
	}
	<-r.stopped
}

func (r *RecordingIndicator) layoutIndicator(gtx layout.Context, th *material.Theme,
	stopBtn *widget.Clickable) layout.Dimensions {

	elapsed := time.Since(r.startTime)

	return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4),
		Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				// Red dot
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					size := 12
					defer clip.Ellipse{Max: image.Pt(size, size)}.Push(gtx.Ops).Pop()
					red := color.NRGBA{R: 220, G: 50, B: 50, A: 255}
					// Blink effect
					if int(elapsed.Seconds())%2 == 0 {
						red.A = 255
					} else {
						red.A = 120
					}
					paint.ColorOp{Color: red}.Add(gtx.Ops)
					paint.PaintOp{}.Add(gtx.Ops)
					return layout.Dimensions{Size: image.Pt(size, size)}
				}),

				// Timer
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: unit.Dp(8)}.Layout(gtx,
						func(gtx layout.Context) layout.Dimensions {
							mins := int(elapsed.Minutes())
							secs := int(elapsed.Seconds()) % 60
							label := material.Body1(th, fmt.Sprintf("%02d:%02d", mins, secs))
							label.Color = color.NRGBA{R: 240, G: 240, B: 240, A: 255}
							return label.Layout(gtx)
						})
				}),

				layout.Flexed(1, layout.Spacer{}.Layout),

				// Stop button
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					btn := material.Button(th, stopBtn, "Stop")
					btn.Background = color.NRGBA{R: 220, G: 50, B: 50, A: 255}
					btn.Color = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
					return btn.Layout(gtx)
				}),
			)
		})
}
