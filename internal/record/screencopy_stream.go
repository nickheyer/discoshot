package record

import (
	"context"
	"fmt"
	"image"
	"syscall"
	"time"

	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
	wlProto "github.com/nickheyer/discoshot/pkg/wayland"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// ScreencopyStream implements continuous screencopy recording for wlroots compositors.
type ScreencopyStream struct {
	stop chan struct{}
}

func (s *ScreencopyStream) Name() string {
	return "wlr-screencopy stream"
}

func (s *ScreencopyStream) Available(env *detect.Environment) bool {
	return env.Session == detect.SessionWayland && env.HasWlrScreencopy
}

func (s *ScreencopyStream) Start(ctx context.Context, region *image.Rectangle, frames chan<- *frame.Frame) error {
	s.stop = make(chan struct{})

	display, err := client.Connect("")
	if err != nil {
		return fmt.Errorf("wayland connect: %w", err)
	}
	defer func() {
		display.Destroy()
		display.Context().Close()
	}()

	registry, err := display.GetRegistry()
	if err != nil {
		return fmt.Errorf("get registry: %w", err)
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

	doStreamRoundtrip(display)

	if screencopyMgr == nil || shm == nil || wlOutput == nil {
		return fmt.Errorf("wlr-screencopy not available for recording")
	}

	targetInterval := time.Second / 30 // 30 fps

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-s.stop:
			return nil
		default:
		}

		start := time.Now()

		f, err := captureOneFrame(display, screencopyMgr, shm, wlOutput, region)
		if err != nil {
			continue // skip frame on error
		}

		select {
		case frames <- f:
		default:
			// Drop frame if channel is full
		}

		elapsed := time.Since(start)
		if elapsed < targetInterval {
			time.Sleep(targetInterval - elapsed)
		}
	}
}

func (s *ScreencopyStream) Stop() error {
	if s.stop != nil {
		close(s.stop)
	}
	return nil
}

func (s *ScreencopyStream) Close() error {
	return nil
}

func captureOneFrame(display *client.Display, mgr *wlProto.ZwlrScreencopyManagerV1,
	shm *client.Shm, output *client.Output, region *image.Rectangle) (*frame.Frame, error) {

	captureFrame, err := mgr.CaptureOutput(1, output)
	if err != nil {
		return nil, err
	}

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

	waitStreamChan(display, bufferCh)

	if bufWidth == 0 || bufHeight == 0 {
		return nil, fmt.Errorf("no buffer info")
	}

	size := int(bufStride) * int(bufHeight)
	fd, err := unix.MemfdCreate("discoshot-record", 0)
	if err != nil {
		return nil, err
	}
	defer syscall.Close(fd)

	syscall.Ftruncate(fd, int64(size))

	data, err := syscall.Mmap(fd, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	defer syscall.Munmap(data)

	pool, err := shm.CreatePool(fd, int32(size))
	if err != nil {
		return nil, err
	}

	buffer, err := pool.CreateBuffer(0, int32(bufWidth), int32(bufHeight), int32(bufStride), shmFormat)
	if err != nil {
		return nil, err
	}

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

	for {
		select {
		case <-failedCh:
			return nil, fmt.Errorf("capture failed")
		case <-readyCh:
			pixFmt := frame.FormatARGB
			switch shmFormat {
			case uint32(client.ShmFormatXrgb8888):
				pixFmt = frame.FormatXRGB
			case uint32(client.ShmFormatArgb8888):
				pixFmt = frame.FormatARGB
			}

			pix := make([]byte, size)
			copy(pix, data)

			f := &frame.Frame{
				Pix:    pix,
				Width:  int(bufWidth),
				Height: int(bufHeight),
				Stride: int(bufStride),
				Format: pixFmt,
			}

			if region != nil {
				return cropRecordFrame(f, *region)
			}
			return f, nil
		default:
			if err := display.Context().Dispatch(); err != nil {
				return nil, err
			}
		}
	}
}

func cropRecordFrame(f *frame.Frame, region image.Rectangle) (*frame.Frame, error) {
	bounds := f.Bounds()
	region = region.Intersect(bounds)
	if region.Empty() {
		return nil, fmt.Errorf("crop region empty")
	}

	bpp := f.Format.BytesPerPixel()
	w := region.Dx()
	h := region.Dy()
	newStride := w * bpp
	pix := make([]byte, newStride*h)

	for y := 0; y < h; y++ {
		srcOff := (region.Min.Y+y)*f.Stride + region.Min.X*bpp
		dstOff := y * newStride
		copy(pix[dstOff:dstOff+newStride], f.Pix[srcOff:srcOff+newStride])
	}

	return &frame.Frame{
		Pix:    pix,
		Width:  w,
		Height: h,
		Stride: newStride,
		Format: f.Format,
	}, nil
}

func doStreamRoundtrip(display *client.Display) {
	cb, err := display.Sync()
	if err != nil {
		return
	}
	done := make(chan struct{})
	cb.SetDoneHandler(func(_ client.CallbackDoneEvent) {
		close(done)
	})
	waitStreamChan(display, done)
}

func waitStreamChan(display *client.Display, ch <-chan struct{}) {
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
