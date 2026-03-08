package detect

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// probeWaylandProtocols connects to the Wayland compositor and checks
// which globals are advertised. This uses a minimal Wayland wire protocol
// implementation to avoid pulling in a full Wayland client library just
// for detection.
func probeWaylandProtocols(env *Environment) {
	conn, err := connectWayland()
	if err != nil {
		log.Printf("detect: wayland connect: %v", err)
		return
	}
	defer conn.Close()

	globals, err := readGlobals(conn)
	if err != nil {
		log.Printf("detect: wayland globals: %v", err)
		return
	}

	for _, g := range globals {
		switch g {
		case "ext_image_copy_capture_manager_v1":
			env.HasExtImageCopyCapture = true
		case "zwlr_screencopy_manager_v1":
			env.HasWlrScreencopy = true
		case "zwlr_layer_shell_v1":
			env.HasLayerShell = true
		}
	}
}

// connectWayland opens a Unix socket connection to the Wayland compositor.
func connectWayland() (net.Conn, error) {
	display := os.Getenv("WAYLAND_DISPLAY")
	if display == "" {
		display = "wayland-0"
	}

	// If it's an absolute path, use it directly
	socketPath := display
	if !filepath.IsAbs(display) {
		runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
		if runtimeDir == "" {
			return nil, fmt.Errorf("XDG_RUNTIME_DIR not set")
		}
		socketPath = filepath.Join(runtimeDir, display)
	}

	return net.Dial("unix", socketPath)
}

// readGlobals does a minimal Wayland handshake to read advertised globals.
// It sends a wl_display.get_registry request and reads wl_registry.global events.
func readGlobals(conn net.Conn) ([]string, error) {
	// Wayland object IDs
	const displayID = 1
	const registryID = 2

	// wl_display.get_registry (opcode 1)
	// Message: object_id(4) + size_opcode(4) + new_id(4) = 12 bytes
	msg := make([]byte, 12)
	binary.LittleEndian.PutUint32(msg[0:4], displayID)
	binary.LittleEndian.PutUint32(msg[4:8], (12<<16)|1) // size=12, opcode=1
	binary.LittleEndian.PutUint32(msg[8:12], registryID)

	if _, err := conn.Write(msg); err != nil {
		return nil, fmt.Errorf("send get_registry: %w", err)
	}

	// Also send wl_display.sync (opcode 0) to know when we've received all globals
	const callbackID = 3
	syncMsg := make([]byte, 12)
	binary.LittleEndian.PutUint32(syncMsg[0:4], displayID)
	binary.LittleEndian.PutUint32(syncMsg[4:8], (12<<16)|0) // size=12, opcode=0
	binary.LittleEndian.PutUint32(syncMsg[8:12], callbackID)

	if _, err := conn.Write(syncMsg); err != nil {
		return nil, fmt.Errorf("send sync: %w", err)
	}

	var globals []string
	header := make([]byte, 8)

	for {
		if _, err := io.ReadFull(conn, header); err != nil {
			return globals, fmt.Errorf("read header: %w", err)
		}

		objectID := binary.LittleEndian.Uint32(header[0:4])
		sizeOpcode := binary.LittleEndian.Uint32(header[4:8])
		size := int(sizeOpcode >> 16)
		opcode := sizeOpcode & 0xFFFF

		// Read the rest of the message body
		bodySize := size - 8
		if bodySize < 0 {
			return globals, fmt.Errorf("invalid message size: %d", size)
		}

		body := make([]byte, bodySize)
		if bodySize > 0 {
			if _, err := io.ReadFull(conn, body); err != nil {
				return globals, fmt.Errorf("read body: %w", err)
			}
		}

		// wl_callback.done on our sync object means all globals have been sent
		if objectID == callbackID && opcode == 0 {
			break
		}

		// wl_registry.global event (opcode 0)
		// body: name(uint32) + interface(string) + version(uint32)
		if objectID == registryID && opcode == 0 {
			if len(body) < 8 {
				continue
			}
			// Skip name (4 bytes)
			strLen := binary.LittleEndian.Uint32(body[4:8])
			if int(strLen)+8 > len(body) {
				continue
			}
			iface := string(body[8 : 8+strLen])
			iface = strings.TrimRight(iface, "\x00")
			globals = append(globals, iface)
		}
	}

	return globals, nil
}

// enumerateWaylandOutputs gets output info. For now, returns a placeholder.
// Full implementation will use wl_output events or compositor-specific IPC.
func enumerateWaylandOutputs() []OutputInfo {
	// Try compositor-specific methods first
	if outputs := trySwayOutputs(); outputs != nil {
		return outputs
	}
	if outputs := tryHyprlandOutputs(); outputs != nil {
		return outputs
	}

	// Fallback: we know there's at least one output but can't get details
	// without a full Wayland client connection. The capture backends will
	// handle output selection.
	return []OutputInfo{{Name: "default", Scale: 1.0}}
}
