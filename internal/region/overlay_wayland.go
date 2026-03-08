package region

import (
	"context"
	"fmt"
	"image"
	"os"
	"syscall"

	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"

	wlProto "github.com/nickheyer/discoshot/pkg/wayland"
)

// WaylandOverlay implements RegionSelector using a Wayland layer-shell surface.
type WaylandOverlay struct{}

func (w *WaylandOverlay) SelectRegion(ctx context.Context, outputs []detect.OutputInfo) (image.Rectangle, error) {
	display, err := client.Connect("")
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("wayland connect: %w", err)
	}
	defer func() {
		display.Destroy()
		display.Context().Close()
	}()

	registry, err := display.GetRegistry()
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("get registry: %w", err)
	}

	var compositor *client.Compositor
	var shm *client.Shm
	var layerShell *wlProto.ZwlrLayerShellV1
	var seat *client.Seat

	registry.SetGlobalHandler(func(event client.RegistryGlobalEvent) {
		switch event.Interface {
		case "wl_compositor":
			compositor = client.NewCompositor(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, compositor)
		case "wl_shm":
			shm = client.NewShm(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, shm)
		case "zwlr_layer_shell_v1":
			layerShell = wlProto.NewZwlrLayerShellV1(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, layerShell)
		case "wl_seat":
			seat = client.NewSeat(display.Context())
			_ = registry.Bind(event.Name, event.Interface, event.Version, seat)
		}
	})

	roundtrip(display)

	if compositor == nil || shm == nil || layerShell == nil {
		return image.Rectangle{}, fmt.Errorf("missing required globals (compositor=%v shm=%v layershell=%v)",
			compositor != nil, shm != nil, layerShell != nil)
	}

	bounds := CombinedBounds(outputs)
	width := bounds.Dx()
	height := bounds.Dy()
	if width == 0 || height == 0 {
		width, height = 1920, 1080
	}

	surface, err := compositor.CreateSurface()
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("create surface: %w", err)
	}

	layerSurface, err := layerShell.GetLayerSurface(surface, nil,
		uint32(wlProto.ZwlrLayerShellV1LayerOverlay), "discoshot-region")
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("get layer surface: %w", err)
	}

	layerSurface.SetSize(uint32(width), uint32(height))
	layerSurface.SetAnchor(uint32(wlProto.ZwlrLayerSurfaceV1AnchorTop |
		wlProto.ZwlrLayerSurfaceV1AnchorBottom |
		wlProto.ZwlrLayerSurfaceV1AnchorLeft |
		wlProto.ZwlrLayerSurfaceV1AnchorRight))
	layerSurface.SetKeyboardInteractivity(uint32(wlProto.ZwlrLayerSurfaceV1KeyboardInteractivityExclusive))

	configured := make(chan struct{}, 1)
	layerSurface.SetConfigureHandler(func(event wlProto.ZwlrLayerSurfaceV1ConfigureEvent) {
		layerSurface.AckConfigure(event.Serial)
		select {
		case configured <- struct{}{}:
		default:
		}
	})

	surface.Commit()
	dispatchUntil(display, configured)

	// Create shm buffer
	stride := width * 4
	size := stride * height
	fd, err := createShmFile(size)
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("create shm: %w", err)
	}

	data, err := syscall.Mmap(fd, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		syscall.Close(fd)
		return image.Rectangle{}, fmt.Errorf("mmap: %w", err)
	}
	defer syscall.Munmap(data)

	pool, err := shm.CreatePool(fd, int32(size))
	if err != nil {
		syscall.Close(fd)
		return image.Rectangle{}, fmt.Errorf("create pool: %w", err)
	}

	buffer, err := pool.CreateBuffer(0, int32(width), int32(height), int32(stride),
		uint32(client.ShmFormatArgb8888))
	if err != nil {
		return image.Rectangle{}, fmt.Errorf("create buffer: %w", err)
	}

	state := &SelectionState{}
	result := make(chan image.Rectangle, 1)
	cancelled := make(chan struct{}, 1)

	if seat != nil {
		pointer, err := seat.GetPointer()
		if err == nil {
			setupPointerHandlers(pointer, state, data, width, height, stride, surface, buffer, result)
		}

		keyboard, err := seat.GetKeyboard()
		if err == nil {
			keyboard.SetKeyHandler(func(event client.KeyboardKeyEvent) {
				if event.State == 1 {
					if event.Key == 1 { // ESC
						select {
						case cancelled <- struct{}{}:
						default:
						}
					}
				}
			})
		}
	}

	// Initial render
	RenderOverlay(data, width, height, stride, state)
	surface.Attach(buffer, 0, 0)
	surface.DamageBuffer(0, 0, int32(width), int32(height))
	surface.Commit()

	// Event loop
	for {
		select {
		case <-ctx.Done():
			return image.Rectangle{}, ctx.Err()
		case <-cancelled:
			return image.Rectangle{}, nil
		case rect := <-result:
			return rect, nil
		default:
			if err := display.Context().Dispatch(); err != nil {
				return image.Rectangle{}, fmt.Errorf("dispatch: %w", err)
			}
		}
	}
}

func (w *WaylandOverlay) Close() error {
	return nil
}

func setupPointerHandlers(pointer *client.Pointer, state *SelectionState,
	buf []byte, width, height, stride int, surface *client.Surface, buffer *client.Buffer,
	result chan<- image.Rectangle) {

	pointer.SetMotionHandler(func(event client.PointerMotionEvent) {
		state.Current.X = int(event.SurfaceX)
		state.Current.Y = int(event.SurfaceY)

		RenderOverlay(buf, width, height, stride, state)
		surface.Attach(buffer, 0, 0)
		surface.DamageBuffer(0, 0, int32(width), int32(height))
		surface.Commit()
	})

	pointer.SetButtonHandler(func(event client.PointerButtonEvent) {
		if event.Button == 272 { // BTN_LEFT
			if event.State == 1 { // pressed
				state.Active = true
				state.Start = state.Current
			} else { // released
				if state.Active {
					state.Active = false
					rect := state.Rect()
					if rect.Dx() > 1 && rect.Dy() > 1 {
						select {
						case result <- rect:
						default:
						}
					}
				}
			}
		}
	})
}

func roundtrip(display *client.Display) {
	cb, err := display.Sync()
	if err != nil {
		return
	}
	done := make(chan struct{})
	cb.SetDoneHandler(func(_ client.CallbackDoneEvent) {
		close(done)
	})
	dispatchUntil(display, done)
}

func dispatchUntil(display *client.Display, done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		default:
			if err := display.Context().Dispatch(); err != nil {
				return
			}
		}
	}
}

// createShmFile creates an anonymous shared memory file.
func createShmFile(size int) (int, error) {
	fd, err := unix.MemfdCreate("discoshot-shm", 0)
	if err != nil {
		// Fallback to temp file
		f, err := os.CreateTemp("", "discoshot-shm-*")
		if err != nil {
			return -1, err
		}
		name := f.Name()
		defer os.Remove(name)
		if err := f.Truncate(int64(size)); err != nil {
			f.Close()
			return -1, err
		}
		fdInt := int(f.Fd())
		newFd, err := syscall.Dup(fdInt)
		f.Close()
		if err != nil {
			return -1, err
		}
		return newFd, nil
	}

	if err := syscall.Ftruncate(fd, int64(size)); err != nil {
		syscall.Close(fd)
		return -1, err
	}

	return fd, nil
}
