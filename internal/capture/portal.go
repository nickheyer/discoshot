package capture

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"net/url"
	"os"

	"github.com/nickheyer/discoshot/internal/detect"
	dbuspkg "github.com/nickheyer/discoshot/pkg/dbus"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// PortalCapturer captures screenshots using the XDG Desktop Portal.
type PortalCapturer struct{}

func (p *PortalCapturer) Name() string {
	return "XDG Desktop Portal"
}

func (p *PortalCapturer) Available(env *detect.Environment) bool {
	return env.HasPortalScreenshot
}

func (p *PortalCapturer) CaptureFullScreen(ctx context.Context, output *detect.OutputInfo) (*frame.Frame, error) {
	uri, err := dbuspkg.PortalScreenshot(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("portal screenshot: %w", err)
	}

	return loadFrameFromURI(uri)
}

func (p *PortalCapturer) CaptureRegion(ctx context.Context, region image.Rectangle) (*frame.Frame, error) {
	// Portal doesn't support region capture directly — capture full screen
	// and crop in post. The caller (chain) handles region selection overlay.
	f, err := p.CaptureFullScreen(ctx, nil)
	if err != nil {
		return nil, err
	}

	return cropFrame(f, region)
}

func (p *PortalCapturer) CaptureWindow(ctx context.Context) (*frame.Frame, error) {
	// Portal Screenshot with interactive=true lets user pick window
	uri, err := dbuspkg.PortalScreenshot(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("portal window capture: %w", err)
	}

	return loadFrameFromURI(uri)
}

func (p *PortalCapturer) Close() error {
	return nil
}

// loadFrameFromURI loads a frame from a file:// URI returned by the portal.
func loadFrameFromURI(uri string) (*frame.Frame, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("parse uri %q: %w", uri, err)
	}

	if u.Scheme != "file" {
		return nil, fmt.Errorf("unsupported uri scheme: %s", u.Scheme)
	}

	f, err := os.Open(u.Path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", u.Path, err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode png: %w", err)
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	stride := width * 4
	pix := make([]byte, stride*height)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, a := img.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
			off := y*stride + x*4
			pix[off+0] = uint8(r >> 8)
			pix[off+1] = uint8(g >> 8)
			pix[off+2] = uint8(b >> 8)
			pix[off+3] = uint8(a >> 8)
		}
	}

	return &frame.Frame{
		Pix:    pix,
		Width:  width,
		Height: height,
		Stride: stride,
		Format: frame.FormatRGBA,
	}, nil
}

// cropFrame extracts a rectangular region from a frame.
func cropFrame(f *frame.Frame, region image.Rectangle) (*frame.Frame, error) {
	// Clamp region to frame bounds
	bounds := f.Bounds()
	region = region.Intersect(bounds)
	if region.Empty() {
		return nil, fmt.Errorf("crop region is empty")
	}

	bpp := f.Format.BytesPerPixel()
	newWidth := region.Dx()
	newHeight := region.Dy()
	newStride := newWidth * bpp
	pix := make([]byte, newStride*newHeight)

	for y := 0; y < newHeight; y++ {
		srcOff := (region.Min.Y+y)*f.Stride + region.Min.X*bpp
		dstOff := y * newStride
		copy(pix[dstOff:dstOff+newStride], f.Pix[srcOff:srcOff+newStride])
	}

	return &frame.Frame{
		Pix:    pix,
		Width:  newWidth,
		Height: newHeight,
		Stride: newStride,
		Format: f.Format,
	}, nil
}
