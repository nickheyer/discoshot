package ui

import (
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/nickheyer/discoshot/internal/config"
)

// ShowSettings opens the settings dialog. Reads and writes config directly.
func ShowSettings() {
	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("discoshot — Settings"),
			app.Size(unit.Dp(500), unit.Dp(400)),
			app.MinSize(unit.Dp(400), unit.Dp(300)),
		)

		th := material.NewTheme()
		th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
		appTheme := DetectTheme()

		// Local state tracks the UI; committed to config on Save
		format := config.Format()
		recordFormat := config.RecordFormat()

		var saveDirEditor widget.Editor
		saveDirEditor.SetText(config.SaveDir())
		saveDirEditor.SingleLine = true

		var pngBtn, jpgBtn widget.Clickable
		var mp4Btn, webmBtn, gifBtn widget.Clickable
		var previewCheck widget.Bool
		previewCheck.Value = config.ShowPreview()
		var copyCheck widget.Bool
		copyCheck.Value = config.CopyAfterSave()

		var saveBtn, cancelBtn widget.Clickable
		var ops op.Ops

		for {
			switch e := w.Event().(type) {
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)

				if pngBtn.Clicked(gtx) {
					format = "png"
				}
				if jpgBtn.Clicked(gtx) {
					format = "jpg"
				}
				if mp4Btn.Clicked(gtx) {
					recordFormat = "mp4"
				}
				if webmBtn.Clicked(gtx) {
					recordFormat = "webm"
				}
				if gifBtn.Clicked(gtx) {
					recordFormat = "gif"
				}

				if saveBtn.Clicked(gtx) {
					dir := strings.TrimSpace(saveDirEditor.Text())
					config.SetSaveDir(dir)
					config.SetFormat(format)
					config.SetRecordFormat(recordFormat)
					config.SetShowPreview(previewCheck.Value)
					config.SetCopyAfterSave(copyCheck.Value)
					os.MkdirAll(dir, 0o755)
					if err := config.Save(); err != nil {
						log.Printf("settings: save error: %v", err)
					}
					w.Perform(system.ActionClose)
				}

				if cancelBtn.Clicked(gtx) {
					w.Perform(system.ActionClose)
				}

				layoutSettingsUI(gtx, th, appTheme,
					format, recordFormat,
					&saveDirEditor,
					&pngBtn, &jpgBtn,
					&mp4Btn, &webmBtn, &gifBtn,
					&previewCheck, &copyCheck,
					&saveBtn, &cancelBtn)

				e.Frame(gtx.Ops)

			case app.DestroyEvent:
				return
			}
		}
	}()
}

func layoutSettingsUI(gtx layout.Context, th *material.Theme, appTheme *Theme,
	format, recordFormat string,
	saveDirEditor *widget.Editor,
	pngBtn, jpgBtn *widget.Clickable,
	mp4Btn, webmBtn, gifBtn *widget.Clickable,
	previewCheck, copyCheck *widget.Bool,
	saveBtn, cancelBtn *widget.Clickable) layout.Dimensions {

	inset := layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(12),
		Left: unit.Dp(16), Right: unit.Dp(16)}

	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				h := material.H5(th, "Settings")
				h.Color = appTheme.TextPrimary
				return h.Layout(gtx)
			}),

			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),

			// Save directory
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body2(th, "Save directory")
						l.Color = appTheme.TextMuted
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						ed := material.Editor(th, saveDirEditor, filepath.Join("~", "Pictures", "discoshot"))
						ed.Color = appTheme.TextPrimary
						return ed.Layout(gtx)
					}),
				)
			}),

			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),

			// Image format
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body2(th, "Screenshot format")
						l.Color = appTheme.TextMuted
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{}.Layout(gtx,
							layout.Rigid(formatButton(th, appTheme, pngBtn, "PNG", format == "png")),
							layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
							layout.Rigid(formatButton(th, appTheme, jpgBtn, "JPEG", format == "jpg")),
						)
					}),
				)
			}),

			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),

			// Recording format
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body2(th, "Recording format")
						l.Color = appTheme.TextMuted
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{}.Layout(gtx,
							layout.Rigid(formatButton(th, appTheme, mp4Btn, "MP4", recordFormat == "mp4")),
							layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
							layout.Rigid(formatButton(th, appTheme, webmBtn, "WebM", recordFormat == "webm")),
							layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
							layout.Rigid(formatButton(th, appTheme, gifBtn, "GIF", recordFormat == "gif")),
						)
					}),
				)
			}),

			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),

			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				cb := material.CheckBox(th, previewCheck, "Show preview after capture")
				cb.Color = appTheme.TextPrimary
				return cb.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				cb := material.CheckBox(th, copyCheck, "Copy to clipboard after save")
				cb.Color = appTheme.TextPrimary
				return cb.Layout(gtx)
			}),

			layout.Flexed(1, layout.Spacer{}.Layout),

			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Spacing: layout.SpaceStart}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(th, cancelBtn, "Cancel")
						btn.Background = appTheme.Surface
						btn.Color = appTheme.OnSurface
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(th, saveBtn, "Save")
						btn.Background = appTheme.Primary
						btn.Color = appTheme.OnPrimary
						return btn.Layout(gtx)
					}),
				)
			}),
		)
	})
}

func formatButton(th *material.Theme, appTheme *Theme, btn *widget.Clickable,
	label string, active bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		b := material.Button(th, btn, label)
		if active {
			b.Background = appTheme.Primary
			b.Color = appTheme.OnPrimary
		} else {
			b.Background = appTheme.Surface
			b.Color = appTheme.OnSurface
		}
		gtx.Constraints.Min = image.Pt(0, 0)
		return b.Layout(gtx)
	}
}
