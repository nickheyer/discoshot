package encode

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/nickheyer/discoshot/pkg/frame"
)

// FFmpegEncoder encodes frames to video using ffmpeg as a subprocess.
// This avoids the CGo dependency on libavcodec and works with any ffmpeg installation.
type FFmpegEncoder struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	width  int
	height int
	fps    int
	format string // "mp4" or "webm"
}

func (e *FFmpegEncoder) Name() string { return "FFmpeg " + e.format }
func (e *FFmpegEncoder) Extension() string {
	return "." + e.format
}

// Start initializes the ffmpeg subprocess for encoding.
func (e *FFmpegEncoder) Start(w io.Writer, width, height, fps int) error {
	e.width = width
	e.height = height
	e.fps = fps
	if e.format == "" {
		e.format = "mp4"
	}

	// Build ffmpeg command
	args := []string{
		"-f", "rawvideo",
		"-pix_fmt", "rgba",
		"-s", fmt.Sprintf("%dx%d", width, height),
		"-r", fmt.Sprintf("%d", fps),
		"-i", "pipe:0",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "23",
		"-pix_fmt", "yuv420p",
		"-f", e.format,
		"pipe:1",
	}

	if e.format == "webm" {
		args = []string{
			"-f", "rawvideo",
			"-pix_fmt", "rgba",
			"-s", fmt.Sprintf("%dx%d", width, height),
			"-r", fmt.Sprintf("%d", fps),
			"-i", "pipe:0",
			"-c:v", "libvpx-vp9",
			"-crf", "30",
			"-b:v", "0",
			"-f", "webm",
			"pipe:1",
		}
	}

	e.cmd = exec.Command("ffmpeg", args...)
	e.cmd.Stdout = w
	e.cmd.Stderr = os.Stderr

	var err error
	e.stdin, err = e.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe: %w", err)
	}

	if err := e.cmd.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	return nil
}

// WriteFrame sends a frame to the ffmpeg process.
func (e *FFmpegEncoder) WriteFrame(f *frame.Frame) error {
	// Convert to RGBA if needed
	img := f.ToRGBA()

	_, err := e.stdin.Write(img.Pix)
	return err
}

// Close finalizes the encoding.
func (e *FFmpegEncoder) Close() error {
	if e.stdin != nil {
		e.stdin.Close()
	}
	if e.cmd != nil {
		return e.cmd.Wait()
	}
	return nil
}
