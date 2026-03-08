package capture

import (
	"context"
	"fmt"
	"image"
	"os"
	"syscall"
	"unsafe"

	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// DRMCapturer implements capture via DRM/KMS framebuffer as a universal fallback.
type DRMCapturer struct{}

func (d *DRMCapturer) Name() string {
	return "DRM/KMS framebuffer"
}

func (d *DRMCapturer) Available(env *detect.Environment) bool {
	// Try to open a DRM device
	for _, path := range []string{"/dev/dri/card0", "/dev/dri/card1"} {
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err == nil {
			f.Close()
			return true
		}
	}
	return false
}

// DRM mode resources ioctl structures
const (
	drmIoctlBase         = 0x64
	drmIoctlModeGetFB    = 0xC01C64AD // DRM_IOCTL_MODE_GETFB
	drmIoctlModeGetCRTC  = 0xC06864A1 // DRM_IOCTL_MODE_GETCRTC
	drmIoctlModeMapDumb  = 0xC01064B3 // DRM_IOCTL_MODE_MAP_DUMB
)

type drmModeFB struct {
	fbID   uint32
	width  uint32
	height uint32
	pitch  uint32
	bpp    uint32
	depth  uint32
	handle uint32
}

type drmModeMapDumb struct {
	handle uint32
	pad    uint32
	offset uint64
}

func (d *DRMCapturer) CaptureFullScreen(ctx context.Context, output *detect.OutputInfo) (*frame.Frame, error) {
	// Try /dev/fb0 first (simpler framebuffer interface)
	f, err := d.captureFromFB("/dev/fb0")
	if err == nil {
		return f, nil
	}

	return nil, fmt.Errorf("DRM/KMS capture: framebuffer not accessible: %w", err)
}

func (d *DRMCapturer) captureFromFB(path string) (*frame.Frame, error) {
	fb, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer fb.Close()

	// Get framebuffer info via FBIOGET_VSCREENINFO
	var vinfo fbVarScreeninfo
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fb.Fd(), 0x4600, uintptr(unsafe.Pointer(&vinfo)))
	if errno != 0 {
		return nil, fmt.Errorf("FBIOGET_VSCREENINFO: %w", errno)
	}

	// Get fixed screen info
	var finfo fbFixScreeninfo
	_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fb.Fd(), 0x4602, uintptr(unsafe.Pointer(&finfo)))
	if errno != 0 {
		return nil, fmt.Errorf("FBIOGET_FSCREENINFO: %w", errno)
	}

	width := int(vinfo.xres)
	height := int(vinfo.yres)
	stride := int(finfo.linelength)
	size := stride * height

	data, err := syscall.Mmap(int(fb.Fd()), 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("mmap: %w", err)
	}
	defer syscall.Munmap(data)

	pix := make([]byte, size)
	copy(pix, data)

	// Determine format from bpp and channel offsets
	pixFmt := frame.FormatBGRA
	if vinfo.bitsPerPixel == 24 {
		pixFmt = frame.FormatRGB
	} else if vinfo.redOffset == 16 {
		pixFmt = frame.FormatBGRA
	} else if vinfo.redOffset == 0 {
		pixFmt = frame.FormatRGBA
	}

	return &frame.Frame{
		Pix:    pix,
		Width:  width,
		Height: height,
		Stride: stride,
		Format: pixFmt,
	}, nil
}

func (d *DRMCapturer) CaptureRegion(ctx context.Context, region image.Rectangle) (*frame.Frame, error) {
	f, err := d.CaptureFullScreen(ctx, nil)
	if err != nil {
		return nil, err
	}
	return cropFrame(f, region)
}

func (d *DRMCapturer) CaptureWindow(ctx context.Context) (*frame.Frame, error) {
	return nil, fmt.Errorf("DRM/KMS: window capture not supported")
}

func (d *DRMCapturer) Close() error {
	return nil
}

// Linux framebuffer ioctl structures
type fbVarScreeninfo struct {
	xres         uint32
	yres         uint32
	xresVirtual  uint32
	yresVirtual  uint32
	xoffset      uint32
	yoffset      uint32
	bitsPerPixel uint32
	grayscale    uint32
	redOffset    uint32
	redLength    uint32
	redMsb       uint32
	greenOffset  uint32
	greenLength  uint32
	greenMsb     uint32
	blueOffset   uint32
	blueLength   uint32
	blueMsb      uint32
	transpOffset uint32
	transpLength uint32
	transpMsb    uint32
	nonstd       uint32
	activate     uint32
	height       uint32
	width        uint32
	accelFlags   uint32
	pixclock     uint32
	leftMargin   uint32
	rightMargin  uint32
	upperMargin  uint32
	lowerMargin  uint32
	hsyncLen     uint32
	vsyncLen     uint32
	sync         uint32
	vmode        uint32
	rotate       uint32
	colorspace   uint32
	reserved     [4]uint32
}

type fbFixScreeninfo struct {
	id         [16]byte
	smemStart  uint64
	smemLen    uint32
	typ        uint32
	typeAux    uint32
	visual     uint32
	xpanstep   uint16
	ypanstep   uint16
	ywrapstep  uint16
	_          uint16
	linelength uint32
	mmioStart  uint64
	mmioLen    uint32
	accel      uint32
	caps       uint16
	reserved   [2]uint16
}
