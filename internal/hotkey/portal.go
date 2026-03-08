package hotkey

import (
	"fmt"
	"log"

	"github.com/godbus/dbus/v5"
	dbuspkg "github.com/nickheyer/discoshot/pkg/dbus"
)

const globalShortcutsIface = "org.freedesktop.portal.GlobalShortcuts"

// PortalManager implements hotkey management via XDG Portal GlobalShortcuts.
type PortalManager struct {
	conn     *dbus.Conn
	events   chan Action
	session  dbus.ObjectPath
	bindings map[string]Action
}

func (p *PortalManager) Register(bindings []Binding) error {
	conn, err := dbuspkg.SessionBus()
	if err != nil {
		return fmt.Errorf("dbus: %w", err)
	}
	p.conn = conn
	p.events = make(chan Action, 10)
	p.bindings = make(map[string]Action)

	portal, err := dbuspkg.PortalObject()
	if err != nil {
		return fmt.Errorf("portal: %w", err)
	}

	// Create session
	sessionToken := dbuspkg.RequestToken()
	token := dbuspkg.RequestToken()
	reqPath, err := dbuspkg.RequestPath(token)
	if err != nil {
		return err
	}

	sigCh := make(chan *dbus.Signal, 1)
	conn.Signal(sigCh)

	matchRule := fmt.Sprintf("type='signal',interface='org.freedesktop.portal.Request',member='Response',path='%s'", reqPath)
	conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, matchRule)

	sessionOpts := map[string]dbus.Variant{
		"handle_token":         dbus.MakeVariant(token),
		"session_handle_token": dbus.MakeVariant(sessionToken),
	}

	call := portal.Call(globalShortcutsIface+".CreateSession", 0, sessionOpts)
	if call.Err != nil {
		return fmt.Errorf("create session: %w", call.Err)
	}

	// Wait for session response
	for sig := range sigCh {
		if sig.Path != reqPath {
			continue
		}
		if len(sig.Body) >= 2 {
			if resp, ok := sig.Body[0].(uint32); ok && resp == 0 {
				if results, ok := sig.Body[1].(map[string]dbus.Variant); ok {
					if sh, ok := results["session_handle"]; ok {
						p.session = dbus.ObjectPath(sh.Value().(string))
					}
				}
			}
		}
		break
	}

	conn.BusObject().Call("org.freedesktop.DBus.RemoveMatch", 0, matchRule)

	if p.session == "" {
		return fmt.Errorf("failed to create shortcuts session")
	}

	// Build shortcuts list
	type shortcutDesc struct {
		ID          string
		Description map[string]dbus.Variant
	}

	var shortcuts []shortcutDesc
	for _, b := range bindings {
		id := string(b.Action)
		p.bindings[id] = b.Action

		trigger := b.Key
		for _, mod := range b.Modifiers {
			trigger = mod + "+" + trigger
		}

		shortcuts = append(shortcuts, shortcutDesc{
			ID: id,
			Description: map[string]dbus.Variant{
				"description":      dbus.MakeVariant(string(b.Action)),
				"preferred_trigger": dbus.MakeVariant(trigger),
			},
		})
	}

	// Bind shortcuts
	token2 := dbuspkg.RequestToken()
	reqPath2, err := dbuspkg.RequestPath(token2)
	if err != nil {
		return err
	}

	matchRule2 := fmt.Sprintf("type='signal',interface='org.freedesktop.portal.Request',member='Response',path='%s'", reqPath2)
	conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, matchRule2)
	defer conn.BusObject().Call("org.freedesktop.DBus.RemoveMatch", 0, matchRule2)

	bindOpts := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(token2),
	}

	call = portal.Call(globalShortcutsIface+".BindShortcuts", 0, p.session, shortcuts, dbuspkg.AppID(), bindOpts)
	if call.Err != nil {
		log.Printf("hotkey: bind shortcuts failed: %v (will use ListShortcuts)", call.Err)
	}

	// Listen for Activated signals
	activatedMatch := fmt.Sprintf("type='signal',interface='%s',member='Activated'", globalShortcutsIface)
	conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, activatedMatch)

	go func() {
		activatedSigCh := make(chan *dbus.Signal, 10)
		conn.Signal(activatedSigCh)
		for sig := range activatedSigCh {
			if sig.Name != globalShortcutsIface+".Activated" {
				continue
			}
			if len(sig.Body) >= 2 {
				if shortcutID, ok := sig.Body[1].(string); ok {
					if action, ok := p.bindings[shortcutID]; ok {
						select {
						case p.events <- action:
						default:
						}
					}
				}
			}
		}
	}()

	return nil
}

func (p *PortalManager) Events() <-chan Action {
	return p.events
}

func (p *PortalManager) Close() error {
	if p.events != nil {
		close(p.events)
	}
	return nil
}
