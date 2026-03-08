package hotkey

import (
	"fmt"
	"log"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// X11Manager implements hotkey management via X11 XGrabKey.
type X11Manager struct {
	conn     *xgb.Conn
	events   chan Action
	bindings map[xproto.Keycode]Action
	stop     chan struct{}
}

// X11 modifier masks
const (
	modShift = xproto.ModMaskShift
	modCtrl  = xproto.ModMaskControl
	modAlt   = xproto.ModMask1
	modSuper = xproto.ModMask4
)

// Key name to keycode mapping (common X11 keycodes)
var x11KeyCodes = map[string]xproto.Keycode{
	"Print":  107,
	"P":      33,
	"S":      39,
	"R":      27,
	"Escape": 9,
}

func (x *X11Manager) Register(bindings []Binding) error {
	conn, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("x11 connect: %w", err)
	}
	x.conn = conn
	x.events = make(chan Action, 10)
	x.bindings = make(map[xproto.Keycode]Action)
	x.stop = make(chan struct{})

	screen := xproto.Setup(conn).DefaultScreen(conn)

	for _, b := range bindings {
		keycode, ok := x11KeyCodes[b.Key]
		if !ok {
			log.Printf("hotkey: unknown key %q, skipping", b.Key)
			continue
		}

		var modMask uint16
		for _, mod := range b.Modifiers {
			switch mod {
			case "Shift":
				modMask |= modShift
			case "Ctrl", "Control":
				modMask |= modCtrl
			case "Alt":
				modMask |= modAlt
			case "Super":
				modMask |= modSuper
			}
		}

		// Grab the key on the root window
		xproto.GrabKey(conn, true, screen.Root, modMask, keycode,
			xproto.GrabModeAsync, xproto.GrabModeAsync)

		// Also grab with NumLock and CapsLock combinations
		xproto.GrabKey(conn, true, screen.Root, modMask|xproto.ModMask2, keycode,
			xproto.GrabModeAsync, xproto.GrabModeAsync)
		xproto.GrabKey(conn, true, screen.Root, modMask|xproto.ModMaskLock, keycode,
			xproto.GrabModeAsync, xproto.GrabModeAsync)

		// Encode action with modifier info in key for lookup
		x.bindings[keycode] = b.Action
	}

	// Start event loop
	go func() {
		for {
			select {
			case <-x.stop:
				return
			default:
			}

			ev, err := conn.WaitForEvent()
			if err != nil {
				continue
			}
			if ev == nil {
				return
			}

			if ke, ok := ev.(xproto.KeyPressEvent); ok {
				if action, ok := x.bindings[ke.Detail]; ok {
					select {
					case x.events <- action:
					default:
					}
				}
			}
		}
	}()

	return nil
}

func (x *X11Manager) Events() <-chan Action {
	return x.events
}

func (x *X11Manager) Close() error {
	if x.stop != nil {
		close(x.stop)
	}
	if x.conn != nil {
		x.conn.Close()
	}
	return nil
}
