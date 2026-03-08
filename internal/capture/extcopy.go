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

// ExtCopyCapturer implements capture via ext-image-copy-capture-v1.
type ExtCopyCapturer struct{}

func (e *ExtCopyCapturer) Name() string {
	return "ext-image-copy-capture-v1"
}

func (e *ExtCopyCapturer) Available(env *detect.Environment) bool {
	return env.Session == detect.SessionWayland && env.HasExtImageCopyCapture
}

func (e *ExtCopyCapturer) CaptureFullScreen(ctx context.Context, output *detect.OutputInfo) (*frame.Frame, error) {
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

	var compositor *client.Compositor
	var shm *client.Shm
	var captureManager *wlProto.ExtImageCopyCaptureManagerV1
	var sourceManager *wlProto.ExtOutputImageCaptureSourceManagerV1
	var wlOutput *client.Output

	registry.SetGlobalHandler(func(event client.RegistryGlobalEvent) {
		switch event.Interface {
		case "wl_compositor":
			compositor = client.NewCompositor(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, compositor)
		case "wl_shm":
			shm = client.NewShm(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, shm)
		case "ext_image_copy_capture_manager_v1":
			captureManager = wlProto.NewExtImageCopyCaptureManagerV1(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, captureManager)
		case "ext_output_image_capture_source_manager_v1":
			sourceManager = wlProto.NewExtOutputImageCaptureSourceManagerV1(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, sourceManager)
		case "wl_output":
			if wlOutput == nil { // take first output
				wlOutput = client.NewOutput(display.Context())
				_ = registry.Bind(event.Name, event.Interface, event.Version, wlOutput)
			}
		}
	})

	doRoundtrip(display)

	if captureManager == nil || sourceManager == nil || shm == nil || wlOutput == nil {
		return nil, fmt.Errorf("ext-image-copy-capture not fully available")
	}

	// Create capture source from the output
	source, err := sourceManager.CreateSource(wlOutput)
	if err != nil {
		return nil, fmt.Errorf("create source: %w", err)
	}

	// Create session
	session, err := captureManager.CreateSession(source, uint32(wlProto.ExtImageCopyCaptureManagerV1OptionsPaintCursors))
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	// Get buffer constraints from session
	var bufWidth, bufHeight uint32
	var shmFormat uint32 = uint32(client.ShmFormatArgb8888)

	session.SetBufferSizeHandler(func(event wlProto.ExtImageCopyCaptureSessionV1BufferSizeEvent) {
		bufWidth = event.Width
		bufHeight = event.Height
	})

	session.SetShmFormatHandler(func(event wlProto.ExtImageCopyCaptureSessionV1ShmFormatEvent) {
		// Prefer ARGB8888 or XRGB8888
		if event.Format == uint32(client.ShmFormatArgb8888) || event.Format == uint32(client.ShmFormatXrgb8888) {
			shmFormat = event.Format
		}
	})

	doneCh := make(chan struct{}, 1)
	session.SetDoneHandler(func(_ wlProto.ExtImageCopyCaptureSessionV1DoneEvent) {
		select {
		case doneCh <- struct{}{}:
		default:
		}
	})

	doRoundtrip(display)
	waitChan(display, doneCh)

	if bufWidth == 0 || bufHeight == 0 {
		return nil, fmt.Errorf("no buffer size received")
	}

	// Create shm buffer
	stride := int(bufWidth) * 4
	size := stride * int(bufHeight)
	fd, err := unix.MemfdCreate("discoshot-capture", 0)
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

	buffer, err := pool.CreateBuffer(0, int32(bufWidth), int32(bufHeight), int32(stride), shmFormat)
	if err != nil {
		return nil, fmt.Errorf("create buffer: %w", err)
	}

	// Create frame and capture
	captureFrame, err := session.CreateFrame()
	if err != nil {
		return nil, fmt.Errorf("create frame: %w", err)
	}

	captureFrame.AttachBuffer(buffer)

	readyCh := make(chan struct{}, 1)
	failedCh := make(chan error, 1)

	captureFrame.SetReadyHandler(func(_ wlProto.ExtImageCopyCaptureFrameV1ReadyEvent) {
		select {
		case readyCh <- struct{}{}:
		default:
		}
	})

	captureFrame.SetFailedHandler(func(event wlProto.ExtImageCopyCaptureFrameV1FailedEvent) {
		select {
		case failedCh <- fmt.Errorf("capture failed (reason=%d)", event.Reason):
		default:
		}
	})

	captureFrame.Capture()

	// Wait for result
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case err := <-failedCh:
			return nil, err
		case <-readyCh:
			// Determine pixel format
			pixFmt := frame.FormatARGB
			if shmFormat == uint32(client.ShmFormatXrgb8888) {
				pixFmt = frame.FormatXRGB
			}

			pix := make([]byte, size)
			copy(pix, data)

			return &frame.Frame{
				Pix:    pix,
				Width:  int(bufWidth),
				Height: int(bufHeight),
				Stride: stride,
				Format: pixFmt,
			}, nil
		default:
			if err := display.Context().Dispatch(); err != nil {
				return nil, fmt.Errorf("dispatch: %w", err)
			}
		}
	}
}

func (e *ExtCopyCapturer) CaptureRegion(ctx context.Context, region image.Rectangle) (*frame.Frame, error) {
	f, err := e.CaptureFullScreen(ctx, nil)
	if err != nil {
		return nil, err
	}
	return cropFrame(f, region)
}

func (e *ExtCopyCapturer) CaptureWindow(ctx context.Context) (*frame.Frame, error) {
	return nil, fmt.Errorf("ext-image-copy-capture: window capture not implemented")
}

func (e *ExtCopyCapturer) Close() error {
	return nil
}

func doRoundtrip(display *client.Display) {
	cb, err := display.Sync()
	if err != nil {
		return
	}
	done := make(chan struct{})
	cb.SetDoneHandler(func(_ client.CallbackDoneEvent) {
		close(done)
	})
	waitChan(display, done)
}

func waitChan(display *client.Display, ch <-chan struct{}) {
	for {
		select {
		case <-ch:
			return
		default:
			if err := display.Context().Dispatch(); err != nil {
				return
			}
		}
	}
}
