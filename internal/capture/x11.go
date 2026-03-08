package capture

import (
	"context"
	"fmt"
	"image"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// X11Capturer implements capture via X11 XGetImage.
type X11Capturer struct {
	conn *xgb.Conn
}

func (x *X11Capturer) Name() string {
	return "X11 XGetImage"
}

func (x *X11Capturer) Available(env *detect.Environment) bool {
	return env.Session == detect.SessionX11
}

func (x *X11Capturer) ensureConn() error {
	if x.conn != nil {
		return nil
	}
	conn, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("x11 connect: %w", err)
	}
	x.conn = conn
	return nil
}

func (x *X11Capturer) CaptureFullScreen(ctx context.Context, output *detect.OutputInfo) (*frame.Frame, error) {
	if err := x.ensureConn(); err != nil {
		return nil, err
	}

	screen := xproto.Setup(x.conn).DefaultScreen(x.conn)
	width := int(screen.WidthInPixels)
	height := int(screen.HeightInPixels)

	return x.captureRect(screen.Root, 0, 0, width, height)
}

func (x *X11Capturer) CaptureRegion(ctx context.Context, region image.Rectangle) (*frame.Frame, error) {
	if err := x.ensureConn(); err != nil {
		return nil, err
	}

	screen := xproto.Setup(x.conn).DefaultScreen(x.conn)
	return x.captureRect(screen.Root, region.Min.X, region.Min.Y, region.Dx(), region.Dy())
}

func (x *X11Capturer) CaptureWindow(ctx context.Context) (*frame.Frame, error) {
	if err := x.ensureConn(); err != nil {
		return nil, err
	}

	reply, err := xproto.GetInputFocus(x.conn).Reply()
	if err != nil {
		return nil, fmt.Errorf("get focus: %w", err)
	}

	geom, err := xproto.GetGeometry(x.conn, xproto.Drawable(reply.Focus)).Reply()
	if err != nil {
		return nil, fmt.Errorf("get geometry: %w", err)
	}

	screen := xproto.Setup(x.conn).DefaultScreen(x.conn)
	trans, err := xproto.TranslateCoordinates(x.conn, reply.Focus, screen.Root, 0, 0).Reply()
	if err != nil {
		return nil, fmt.Errorf("translate coords: %w", err)
	}

	return x.captureRect(screen.Root,
		int(trans.DstX), int(trans.DstY),
		int(geom.Width), int(geom.Height))
}

func (x *X11Capturer) captureRect(root xproto.Window, px, py, width, height int) (*frame.Frame, error) {
	reply, err := xproto.GetImage(x.conn, xproto.ImageFormatZPixmap,
		xproto.Drawable(root),
		int16(px), int16(py), uint16(width), uint16(height),
		0xFFFFFFFF).Reply()
	if err != nil {
		return nil, fmt.Errorf("get image: %w", err)
	}

	screen := xproto.Setup(x.conn).DefaultScreen(x.conn)
	pixFmt := frame.FormatBGRA
	if screen.RootDepth == 24 {
		pixFmt = frame.FormatXRGB
	}

	return &frame.Frame{
		Pix:    reply.Data,
		Width:  width,
		Height: height,
		Stride: width * int(reply.Depth+7) / 8, // approximate stride
		Format: pixFmt,
	}, nil
}

func (x *X11Capturer) Close() error {
	if x.conn != nil {
		x.conn.Close()
		x.conn = nil
	}
	return nil
}
