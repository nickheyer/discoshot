package clipboard

import (
	"bytes"
	"fmt"
	"os/exec"
)

// X11Clipboard implements Clipboard using xclip.
type X11Clipboard struct{}

func (c *X11Clipboard) CopyImage(pngData []byte) error {
	cmd := exec.Command("xclip", "-selection", "clipboard", "-t", "image/png")
	cmd.Stdin = bytesReader(pngData)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("xclip: %w", err)
	}
	return nil
}

func (c *X11Clipboard) CopyText(text string) error {
	cmd := exec.Command("xclip", "-selection", "clipboard")
	cmd.Stdin = bytesReader([]byte(text))
	return cmd.Run()
}

func (c *X11Clipboard) Close() error {
	return nil
}

// bytesReader creates a *bytes.Reader from a byte slice.
func bytesReader(data []byte) *bytes.Reader {
	return bytes.NewReader(data)
}
