package clipboard

import (
	"fmt"
	"os/exec"
)

// WaylandClipboard implements Clipboard using wl-copy.
type WaylandClipboard struct{}

func (c *WaylandClipboard) CopyImage(pngData []byte) error {
	cmd := exec.Command("wl-copy", "--type", "image/png")
	cmd.Stdin = bytesReader(pngData)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("wl-copy: %w", err)
	}
	return nil
}

func (c *WaylandClipboard) CopyText(text string) error {
	cmd := exec.Command("wl-copy")
	cmd.Stdin = bytesReader([]byte(text))
	return cmd.Run()
}

func (c *WaylandClipboard) Close() error {
	return nil
}
