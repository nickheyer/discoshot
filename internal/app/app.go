package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/nickheyer/discoshot/internal/capture"
	"github.com/nickheyer/discoshot/internal/config"
	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/internal/encode"
	"github.com/nickheyer/discoshot/internal/hotkey"
	"github.com/nickheyer/discoshot/internal/record"
	"github.com/nickheyer/discoshot/internal/region"
	"github.com/nickheyer/discoshot/internal/tray"
	"github.com/nickheyer/discoshot/internal/ui"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// App is the main application controller.
type App struct {
	env       *detect.Environment
	chain     *capture.Chain
	selector  region.RegionSelector
	hotkeys   hotkey.Manager
	tray      *tray.TrayItem
	session   *record.Session
	uiActions chan ui.Action
}

// New creates the application, detecting environment and setting up components.
func New() (*App, error) {
	config.Init()
	env := detect.Detect()

	a := &App{
		env:   env,
		chain: capture.NewChain(env),
	}

	os.MkdirAll(config.SaveDir(), 0o755)

	return a, nil
}

// Run starts the main application loop.
func (a *App) Run() error {
	log.Printf("discoshot starting")
	log.Printf("environment:\n%s", a.env)

	a.selector = region.NewSelector(a.env)

	a.hotkeys = hotkey.NewManager(a.env)
	if err := a.hotkeys.Register(config.Hotkeys()); err != nil {
		log.Printf("hotkey registration failed: %v", err)
	}

	trayItem, err := tray.NewTrayItem(a.handleTrayAction)
	if err != nil {
		log.Printf("tray setup failed: %v (continuing without tray)", err)
	} else {
		a.tray = trayItem
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	a.uiActions = make(chan ui.Action, 10)

	// Route hotkey and signal events in background
	go func() {
		for {
			select {
			case sig := <-sigCh:
				log.Printf("received signal: %v", sig)
				a.uiActions <- ui.ActionQuit
			case action := <-a.hotkeys.Events():
				log.Printf("hotkey: %s", action)
				a.uiActions <- ui.Action(action)
			}
		}
	}()

	// Route UI actions to handler in background
	go func() {
		for action := range a.uiActions {
			a.handleAction(hotkey.Action(action))
		}
	}()

	log.Println("discoshot ready")

	// Show main window and block on Gio event loop.
	// The window can be closed without quitting — the app stays
	// alive via tray icon and hotkeys. Explicit "quit" action
	// calls os.Exit.
	ui.RunMainWindow(a.uiActions)

	return a.Close()
}

func (a *App) handleTrayAction(action string) {
	a.handleAction(hotkey.Action(action))
}

func (a *App) handleAction(action hotkey.Action) {
	switch action {
	case hotkey.ActionScreenshot:
		go a.doScreenshot(false)
	case hotkey.ActionRegionCapture:
		go a.doScreenshot(true)
	case hotkey.ActionWindowCapture:
		go a.doWindowCapture()
	case hotkey.ActionRecordScreen:
		go a.doRecord(false)
	case hotkey.ActionRecordRegion:
		go a.doRecord(true)
	case "show_window":
		ui.ShowMainWindow(a.uiActions)
	case "settings":
		ui.ShowSettings()
	case "quit":
		a.Close()
		os.Exit(0)
	}
}

func (a *App) doScreenshot(withRegion bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var f *frame.Frame
	var err error

	if withRegion {
		rect, err := a.selector.SelectRegion(ctx, a.env.Outputs)
		if err != nil || rect.Empty() {
			log.Printf("region selection cancelled")
			return
		}
		f, err = a.chain.CaptureRegion(ctx, rect)
	} else {
		var output *detect.OutputInfo
		if len(a.env.Outputs) > 0 {
			output = &a.env.Outputs[0]
		}
		f, err = a.chain.CaptureFullScreen(ctx, output)
	}

	if err != nil {
		log.Printf("capture error: %v", err)
		return
	}

	savePath := a.generateSavePath()

	if config.ShowPreview() {
		result := ui.ShowPreview(f, a.env, savePath)
		log.Printf("preview result: %v", result.Action)
	} else {
		a.saveFrame(f, savePath)
	}
}

func (a *App) doWindowCapture() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	f, err := a.chain.CaptureWindow(ctx)
	if err != nil {
		log.Printf("window capture error: %v", err)
		return
	}

	savePath := a.generateSavePath()
	if config.ShowPreview() {
		ui.ShowPreview(f, a.env, savePath)
	} else {
		a.saveFrame(f, savePath)
	}
}

func (a *App) doRecord(withRegion bool) {
	if a.session != nil && a.session.State() == record.StateRecording {
		if err := a.session.Stop(); err != nil {
			log.Printf("stop recording error: %v", err)
		}
		return
	}

	a.session = record.NewSession(a.env)

	frames, err := a.session.Start(nil)
	if err != nil {
		log.Printf("start recording error: %v", err)
		return
	}

	indicator := ui.NewRecordingIndicator()
	indicator.Show()

	savePath := a.generateRecordPath()
	outFile, err := os.Create(savePath)
	if err != nil {
		log.Printf("create record file: %v", err)
		return
	}

	go func() {
		defer outFile.Close()

		switch config.RecordFormat() {
		case "gif":
			gifEnc := &encode.GIFEncoder{Delay: 100 / config.RecordFPS(), Dither: true}
			for f := range frames {
				gifEnc.AddFrame(f)
			}
			if err := gifEnc.Encode(outFile); err != nil {
				log.Printf("gif encode error: %v", err)
			}
		default:
			videoEnc := &encode.FFmpegEncoder{}
			videoEnc.Start(outFile, 1920, 1080, config.RecordFPS())
			for f := range frames {
				videoEnc.WriteFrame(f)
			}
			videoEnc.Close()
		}

		log.Printf("recording saved to %s", savePath)
	}()

	<-indicator.StopCh()
	a.session.Stop()
	indicator.Close()
}

func (a *App) generateSavePath() string {
	ext := ".png"
	if f := config.Format(); f == "jpg" || f == "jpeg" {
		ext = ".jpg"
	}
	filename := fmt.Sprintf("screenshot_%s%s",
		time.Now().Format("2006-01-02_15-04-05"), ext)
	return filepath.Join(config.SaveDir(), filename)
}

func (a *App) generateRecordPath() string {
	ext := ".mp4"
	switch config.RecordFormat() {
	case "webm":
		ext = ".webm"
	case "gif":
		ext = ".gif"
	}
	filename := fmt.Sprintf("recording_%s%s",
		time.Now().Format("2006-01-02_15-04-05"), ext)
	return filepath.Join(config.SaveDir(), filename)
}

func (a *App) saveFrame(f *frame.Frame, path string) {
	outFile, err := os.Create(path)
	if err != nil {
		log.Printf("save error: %v", err)
		return
	}
	defer outFile.Close()

	var enc encode.ImageEncoder
	switch config.Format() {
	case "jpg", "jpeg":
		enc = &encode.JPEGEncoder{Quality: config.JPEGQuality()}
	default:
		enc = &encode.PNGEncoder{}
	}

	if err := enc.Encode(outFile, f); err != nil {
		log.Printf("encode error: %v", err)
		return
	}

	log.Printf("saved to %s", path)
}

// Close shuts down all components.
func (a *App) Close() error {
	if a.tray != nil {
		a.tray.Close()
	}
	if a.hotkeys != nil {
		a.hotkeys.Close()
	}
	if a.selector != nil {
		a.selector.Close()
	}
	if a.chain != nil {
		a.chain.Close()
	}
	if a.session != nil {
		a.session.Close()
	}
	return nil
}
