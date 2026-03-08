package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"

	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/nickheyer/discoshot/internal/clipboard"
	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/internal/encode"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// PreviewAction represents what the user chose in the preview window.
type PreviewAction int

const (
	ActionNone PreviewAction = iota
	ActionSave
	ActionCopy
	ActionDiscard
)

// PreviewResult contains the user's choice and save path.
type PreviewResult struct {
	Action PreviewAction
	Path   string
}

// ShowPreview displays the captured frame in a Gio window with action buttons.
func ShowPreview(f *frame.Frame, env *detect.Environment, savePath string) PreviewResult {
	result := PreviewResult{}

	img := f.ToNRGBA()

	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("discoshot — Preview"),
			app.Size(unit.Dp(float32(f.Width)/2), unit.Dp(float32(f.Height)/2+60)),
			app.MinSize(unit.Dp(400), unit.Dp(300)),
		)

		th := material.NewTheme()
		th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
		appTheme := DetectTheme()

		var saveBtn, copyBtn, discardBtn widget.Clickable
		var imgOp paint.ImageOp

		imgOp = paint.NewImageOp(img)

		var ops op.Ops

		for {
			switch e := w.Event().(type) {
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)

				// Handle keyboard shortcuts
				for {
					ev, ok := gtx.Event(
						key.Filter{Name: "S", Required: key.ModCtrl},
						key.Filter{Name: "C", Required: key.ModCtrl},
						key.Filter{Name: key.NameEscape},
					)
					if !ok {
						break
					}
					if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
						switch {
						case ke.Name == "S" && ke.Modifiers.Contain(key.ModCtrl):
							result = doSave(f, savePath)
							w.Perform(system.ActionClose)
						case ke.Name == "C" && ke.Modifiers.Contain(key.ModCtrl):
							result = doCopy(f, env)
							w.Perform(system.ActionClose)
						case ke.Name == key.NameEscape:
							result.Action = ActionDiscard
							w.Perform(system.ActionClose)
						}
					}
				}

				// Handle button clicks
				if saveBtn.Clicked(gtx) {
					result = doSave(f, savePath)
					w.Perform(system.ActionClose)
				}
				if copyBtn.Clicked(gtx) {
					result = doCopy(f, env)
					w.Perform(system.ActionClose)
				}
				if discardBtn.Clicked(gtx) {
					result.Action = ActionDiscard
					w.Perform(system.ActionClose)
				}

				layoutPreview(gtx, th, appTheme, imgOp, img.Bounds(),
					&saveBtn, &copyBtn, &discardBtn, savePath)

				e.Frame(gtx.Ops)

			case app.DestroyEvent:
				return
			}
		}
	}()

	app.Main()
	return result
}

func layoutPreview(gtx layout.Context, th *material.Theme, appTheme *Theme,
	imgOp paint.ImageOp, imgBounds image.Rectangle,
	saveBtn, copyBtn, discardBtn *widget.Clickable, savePath string) layout.Dimensions {

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		// Image area
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				// Scale image to fit
				imgW := float32(imgBounds.Dx())
				imgH := float32(imgBounds.Dy())
				maxW := float32(gtx.Constraints.Max.X)
				maxH := float32(gtx.Constraints.Max.Y)

				scale := maxW / imgW
				if s := maxH / imgH; s < scale {
					scale = s
				}
				if scale > 1 {
					scale = 1
				}

				w := int(imgW * scale)
				h := int(imgH * scale)

				defer clip.Rect{Max: image.Pt(w, h)}.Push(gtx.Ops).Pop()
				imgOp.Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)

				return layout.Dimensions{Size: image.Pt(w, h)}
			})
		}),

		// Button bar
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8),
				Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Spacing: layout.SpaceStart, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Body2(th, fmt.Sprintf("Save to: %s", savePath))
							lbl.Color = appTheme.TextMuted
							return lbl.Layout(gtx)
						}),
						layout.Flexed(1, layout.Spacer{}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: unit.Dp(8)}.Layout(gtx,
								func(gtx layout.Context) layout.Dimensions {
									btn := material.Button(th, discardBtn, "Discard")
									btn.Background = appTheme.Danger
									btn.Color = appTheme.OnDanger
									return btn.Layout(gtx)
								})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: unit.Dp(8)}.Layout(gtx,
								func(gtx layout.Context) layout.Dimensions {
									btn := material.Button(th, copyBtn, "Copy (Ctrl+C)")
									btn.Background = appTheme.Surface
									btn.Color = appTheme.OnSurface
									return btn.Layout(gtx)
								})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: unit.Dp(8)}.Layout(gtx,
								func(gtx layout.Context) layout.Dimensions {
									btn := material.Button(th, saveBtn, "Save (Ctrl+S)")
									btn.Background = appTheme.Primary
									btn.Color = appTheme.OnPrimary
									return btn.Layout(gtx)
								})
						}),
					)
				})
		}),
	)
}

func doSave(f *frame.Frame, path string) PreviewResult {
	enc := &encode.PNGEncoder{}
	outFile, err := os.Create(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "save error: %v\n", err)
		return PreviewResult{Action: ActionNone}
	}
	defer outFile.Close()

	if err := enc.Encode(outFile, f); err != nil {
		fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
		return PreviewResult{Action: ActionNone}
	}

	return PreviewResult{Action: ActionSave, Path: path}
}

func doCopy(f *frame.Frame, env *detect.Environment) PreviewResult {
	var buf bytes.Buffer
	img := f.ToRGBA()
	if err := png.Encode(&buf, img); err != nil {
		fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
		return PreviewResult{Action: ActionNone}
	}

	cb := clipboard.New(env)
	defer cb.Close()

	if err := cb.CopyImage(buf.Bytes()); err != nil {
		fmt.Fprintf(os.Stderr, "copy error: %v\n", err)
		return PreviewResult{Action: ActionNone}
	}

	return PreviewResult{Action: ActionCopy}
}

// Ensure event.Filter is implemented (compile check)
var _ event.Filter = key.Filter{}
