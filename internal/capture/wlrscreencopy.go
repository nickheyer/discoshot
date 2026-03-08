package capture

import (
	"context"
	"fmt"
	"image"
	"syscall"

	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
	wlProto "github.com/nickheyer/discoshot/pkg/wayland"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// WlrScreencopyCapturer implements capture via wlr-screencopy-unstable-v1.
type WlrScreencopyCapturer struct{}

func (w *WlrScreencopyCapturer) Name() string {
	return "wlr-screencopy-unstable-v1"
}

func (w *WlrScreencopyCapturer) Available(env *detect.Environment) bool {
	return env.Session == detect.SessionWayland && env.HasWlrScreencopy
}

func (w *WlrScreencopyCapturer) CaptureFullScreen(ctx context.Context, output *detect.OutputInfo) (*frame.Frame, error) {
	display, err := client.Connect("")
	if err != nil {
		return nil, fmt.Errorf("wayland connect: %w", err)
	}
	defer func() {
		display.Destroy()
		display.Context().Close()
	}()

	registry, err := display.GetRegistry()
	if err != nil {
		return nil, fmt.Errorf("get registry: %w", err)
	}

	var shm *client.Shm
	var screencopyMgr *wlProto.ZwlrScreencopyManagerV1
	var wlOutput *client.Output

	registry.SetGlobalHandler(func(event client.RegistryGlobalEvent) {
		switch event.Interface {
		case "wl_shm":
			shm = client.NewShm(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, shm)
		case "zwlr_screencopy_manager_v1":
			screencopyMgr = wlProto.NewZwlrScreencopyManagerV1(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, screencopyMgr)
		case "wl_output":
			if wlOutput == nil {
				wlOutput = client.NewOutput(display.Context())
				_ = registry.Bind(event.Name, event.Interface, event.Version, wlOutput)
			}
		}
	})

	doRoundtrip(display)

	if screencopyMgr == nil || shm == nil || wlOutput == nil {
		return nil, fmt.Errorf("wlr-screencopy not fully available")
	}

	// Capture output (with cursor)
	captureFrame, err := screencopyMgr.CaptureOutput(1, wlOutput)
	if err != nil {
		return nil, fmt.Errorf("capture output: %w", err)
	}

	// Wait for buffer event to get dimensions and format
	var bufWidth, bufHeight, bufStride uint32
	var shmFormat uint32

	bufferCh := make(chan struct{}, 1)
	captureFrame.SetBufferHandler(func(event wlProto.ZwlrScreencopyFrameV1BufferEvent) {
		shmFormat = event.Format
		bufWidth = event.Width
		bufHeight = event.Height
		bufStride = event.Stride
		select {
		case bufferCh <- struct{}{}:
		default:
		}
	})

	waitChan(display, bufferCh)

	if bufWidth == 0 || bufHeight == 0 {
		return nil, fmt.Errorf("no buffer info received")
	}

	// Create shm buffer
	size := int(bufStride) * int(bufHeight)
	fd, err := unix.MemfdCreate("discoshot-screencopy", 0)
	if err != nil {
		return nil, fmt.Errorf("memfd_create: %w", err)
	}
	defer syscall.Close(fd)

	if err := syscall.Ftruncate(fd, int64(size)); err != nil {
		return nil, fmt.Errorf("ftruncate: %w", err)
	}

	data, err := syscall.Mmap(fd, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("mmap: %w", err)
	}
	defer syscall.Munmap(data)

	pool, err := shm.CreatePool(fd, int32(size))
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	buffer, err := pool.CreateBuffer(0, int32(bufWidth), int32(bufHeight), int32(bufStride), shmFormat)
	if err != nil {
		return nil, fmt.Errorf("create buffer: %w", err)
	}

	// Attach buffer and start copy
	readyCh := make(chan struct{}, 1)
	failedCh := make(chan struct{}, 1)

	captureFrame.SetReadyHandler(func(_ wlProto.ZwlrScreencopyFrameV1ReadyEvent) {
		select {
		case readyCh <- struct{}{}:
		default:
		}
	})

	captureFrame.SetFailedHandler(func(_ wlProto.ZwlrScreencopyFrameV1FailedEvent) {
		select {
		case failedCh <- struct{}{}:
		default:
		}
	})

	captureFrame.Copy(buffer)

	// Wait for result
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-failedCh:
			return nil, fmt.Errorf("wlr-screencopy capture failed")
		case <-readyCh:
			pixFmt := shmFormatToPixelFormat(shmFormat)

			pix := make([]byte, size)
			copy(pix, data)

			return &frame.Frame{
				Pix:    pix,
				Width:  int(bufWidth),
				Height: int(bufHeight),
				Stride: int(bufStride),
				Format: pixFmt,
			}, nil
		default:
			if err := display.Context().Dispatch(); err != nil {
				return nil, fmt.Errorf("dispatch: %w", err)
			}
		}
	}
}

func (w *WlrScreencopyCapturer) CaptureRegion(ctx context.Context, region image.Rectangle) (*frame.Frame, error) {
	f, err := w.CaptureFullScreen(ctx, nil)
	if err != nil {
		return nil, err
	}
	return cropFrame(f, region)
}

func (w *WlrScreencopyCapturer) CaptureWindow(ctx context.Context) (*frame.Frame, error) {
	return nil, fmt.Errorf("wlr-screencopy: window capture not implemented")
}

func (w *WlrScreencopyCapturer) Close() error {
	return nil
}

func shmFormatToPixelFormat(format uint32) frame.PixelFormat {
	switch format {
	case uint32(client.ShmFormatArgb8888):
		return frame.FormatARGB
	case uint32(client.ShmFormatXrgb8888):
		return frame.FormatXRGB
	default:
		// Most wlroots compositors use ARGB8888
		return frame.FormatARGB
	}
}
