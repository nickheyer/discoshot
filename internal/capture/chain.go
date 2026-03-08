package capture

import (
	"context"
	"fmt"
	"image"
	"log"

	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// Chain tries capture backends in priority order, caching the first success.
type Chain struct {
	backends []Capturer
	active   Capturer
	env      *detect.Environment
}

// NewChain creates a capture chain for the given environment.
// Backends are ordered by priority (highest first).
func NewChain(env *detect.Environment) *Chain {
	c := &Chain{env: env}

	// Build the backend list based on what's available
	// Priority order matches the plan
	all := []Capturer{
		&ExtCopyCapturer{},      // Priority 1: ext-image-copy-capture-v1
		&WlrScreencopyCapturer{}, // Priority 2: wlr-screencopy
		&PortalCapturer{},        // Priority 3: XDG Desktop Portal
		&X11Capturer{},           // Priority 4: X11 XGetImage
		&DRMCapturer{},           // Priority 5: DRM/KMS fallback
	}

	for _, b := range all {
		if b.Available(env) {
			log.Printf("capture: backend %q available", b.Name())
			c.backends = append(c.backends, b)
		} else {
			log.Printf("capture: backend %q not available", b.Name())
		}
	}

	return c
}

func (c *Chain) Name() string {
	if c.active != nil {
		return fmt.Sprintf("Chain(%s)", c.active.Name())
	}
	return "Chain"
}

func (c *Chain) Available(env *detect.Environment) bool {
	return len(c.backends) > 0
}

func (c *Chain) CaptureFullScreen(ctx context.Context, output *detect.OutputInfo) (*frame.Frame, error) {
	if c.active != nil {
		return c.active.CaptureFullScreen(ctx, output)
	}

	for _, b := range c.backends {
		f, err := b.CaptureFullScreen(ctx, output)
		if err != nil {
			log.Printf("capture: %s failed: %v, trying next", b.Name(), err)
			continue
		}
		c.active = b
		log.Printf("capture: using %s", b.Name())
		return f, nil
	}

	return nil, fmt.Errorf("all capture backends failed")
}

func (c *Chain) CaptureRegion(ctx context.Context, region image.Rectangle) (*frame.Frame, error) {
	if c.active != nil {
		return c.active.CaptureRegion(ctx, region)
	}

	for _, b := range c.backends {
		f, err := b.CaptureRegion(ctx, region)
		if err != nil {
			log.Printf("capture: %s region failed: %v, trying next", b.Name(), err)
			continue
		}
		c.active = b
		return f, nil
	}

	return nil, fmt.Errorf("all capture backends failed for region capture")
}

func (c *Chain) CaptureWindow(ctx context.Context) (*frame.Frame, error) {
	if c.active != nil {
		return c.active.CaptureWindow(ctx)
	}

	for _, b := range c.backends {
		f, err := b.CaptureWindow(ctx)
		if err != nil {
			log.Printf("capture: %s window failed: %v, trying next", b.Name(), err)
			continue
		}
		c.active = b
		return f, nil
	}

	return nil, fmt.Errorf("all capture backends failed for window capture")
}

func (c *Chain) Close() error {
	for _, b := range c.backends {
		b.Close()
	}
	return nil
}

// ActiveBackend returns the currently cached backend, or nil if none yet.
func (c *Chain) ActiveBackend() Capturer {
	return c.active
}

// Reset clears the cached backend, forcing the next capture to try all backends.
func (c *Chain) Reset() {
	c.active = nil
}
