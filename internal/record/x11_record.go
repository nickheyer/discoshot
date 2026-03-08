package record

import (
	"context"
	"fmt"
	"image"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// X11Recorder implements recording via X11 XGetImage polling.
type X11Recorder struct {
	conn *xgb.Conn
	stop chan struct{}
}

func (x *X11Recorder) Name() string {
	return "X11 XGetImage loop"
}

func (x *X11Recorder) Available(env *detect.Environment) bool {
	return env.Session == detect.SessionX11
}

func (x *X11Recorder) Start(ctx context.Context, region *image.Rectangle, frames chan<- *frame.Frame) error {
	conn, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("x11 connect: %w", err)
	}
	x.conn = conn
	x.stop = make(chan struct{})

	screen := xproto.Setup(conn).DefaultScreen(conn)

	px, py := 0, 0
	width := int(screen.WidthInPixels)
	height := int(screen.HeightInPixels)
	if region != nil {
		px = region.Min.X
		py = region.Min.Y
		width = region.Dx()
		height = region.Dy()
	}

	targetInterval := time.Second / 30 // 30 fps

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-x.stop:
			return nil
		default:
		}

		start := time.Now()

		reply, err := xproto.GetImage(conn, xproto.ImageFormatZPixmap,
			xproto.Drawable(screen.Root),
			int16(px), int16(py), uint16(width), uint16(height),
			0xFFFFFFFF).Reply()
		if err != nil {
			continue
		}

		pixFmt := frame.FormatBGRA
		if screen.RootDepth == 24 {
			pixFmt = frame.FormatXRGB
		}

		f := &frame.Frame{
			Pix:    reply.Data,
			Width:  width,
			Height: height,
			Stride: width * 4,
			Format: pixFmt,
		}

		select {
		case frames <- f:
		default:
			// Drop frame
		}

		elapsed := time.Since(start)
		if elapsed < targetInterval {
			time.Sleep(targetInterval - elapsed)
		}
	}
}

func (x *X11Recorder) Stop() error {
	if x.stop != nil {
		close(x.stop)
	}
	return nil
}

func (x *X11Recorder) Close() error {
	if x.conn != nil {
		x.conn.Close()
		x.conn = nil
	}
	return nil
}
