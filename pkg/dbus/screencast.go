package dbus

import (
	"context"
	"fmt"

	"github.com/godbus/dbus/v5"
)

const screenCastIface = "org.freedesktop.portal.ScreenCast"

// ScreenCastSession holds the state for a Portal ScreenCast session.
type ScreenCastSession struct {
	SessionHandle dbus.ObjectPath
	PipeWireNode  uint32
	PipeWireFD    int
}

// CreateScreenCastSession sets up a new portal ScreenCast session and selects sources.
func CreateScreenCastSession(ctx context.Context) (*ScreenCastSession, error) {
	bus, err := SessionBus()
	if err != nil {
		return nil, fmt.Errorf("dbus connect: %w", err)
	}

	portal, err := PortalObject()
	if err != nil {
		return nil, fmt.Errorf("portal object: %w", err)
	}

	// Create session
	sessionToken := RequestToken()
	token := RequestToken()
	reqPath, err := RequestPath(token)
	if err != nil {
		return nil, err
	}

	sigCh := make(chan *dbus.Signal, 1)
	bus.Signal(sigCh)
	defer bus.RemoveSignal(sigCh)

	matchRule := fmt.Sprintf("type='signal',sender='%s',interface='org.freedesktop.portal.Request',member='Response',path='%s'",
		portalDest, reqPath)
	bus.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, matchRule)
	defer bus.BusObject().Call("org.freedesktop.DBus.RemoveMatch", 0, matchRule)

	sessionOpts := map[string]dbus.Variant{
		"handle_token":  dbus.MakeVariant(token),
		"session_handle_token": dbus.MakeVariant(sessionToken),
	}

	call := portal.Call(screenCastIface+".CreateSession", 0, sessionOpts)
	if call.Err != nil {
		return nil, fmt.Errorf("create session: %w", call.Err)
	}

	// Wait for response
	var sessionHandle dbus.ObjectPath
	if err := waitPortalResponse(ctx, sigCh, reqPath, func(results map[string]dbus.Variant) error {
		sh, ok := results["session_handle"]
		if !ok {
			return fmt.Errorf("no session_handle in response")
		}
		sessionHandle = dbus.ObjectPath(sh.Value().(string))
		return nil
	}); err != nil {
		return nil, fmt.Errorf("create session response: %w", err)
	}

	// Select sources
	token2 := RequestToken()
	reqPath2, err := RequestPath(token2)
	if err != nil {
		return nil, err
	}

	matchRule2 := fmt.Sprintf("type='signal',sender='%s',interface='org.freedesktop.portal.Request',member='Response',path='%s'",
		portalDest, reqPath2)
	bus.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, matchRule2)
	defer bus.BusObject().Call("org.freedesktop.DBus.RemoveMatch", 0, matchRule2)

	sourceOpts := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(token2),
		"types":        dbus.MakeVariant(uint32(1)), // MONITOR
		"multiple":     dbus.MakeVariant(false),
	}

	call = portal.Call(screenCastIface+".SelectSources", 0, sessionHandle, sourceOpts)
	if call.Err != nil {
		return nil, fmt.Errorf("select sources: %w", call.Err)
	}

	if err := waitPortalResponse(ctx, sigCh, reqPath2, nil); err != nil {
		return nil, fmt.Errorf("select sources response: %w", err)
	}

	// Start
	token3 := RequestToken()
	reqPath3, err := RequestPath(token3)
	if err != nil {
		return nil, err
	}

	matchRule3 := fmt.Sprintf("type='signal',sender='%s',interface='org.freedesktop.portal.Request',member='Response',path='%s'",
		portalDest, reqPath3)
	bus.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, matchRule3)
	defer bus.BusObject().Call("org.freedesktop.DBus.RemoveMatch", 0, matchRule3)

	startOpts := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(token3),
	}

	call = portal.Call(screenCastIface+".Start", 0, sessionHandle, AppID(), startOpts)
	if call.Err != nil {
		return nil, fmt.Errorf("start: %w", call.Err)
	}

	result := &ScreenCastSession{SessionHandle: sessionHandle}

	if err := waitPortalResponse(ctx, sigCh, reqPath3, func(results map[string]dbus.Variant) error {
		streams, ok := results["streams"]
		if !ok {
			return fmt.Errorf("no streams in response")
		}

		// streams is an array of (node_id, properties) tuples
		streamList, ok := streams.Value().([]interface{})
		if !ok || len(streamList) == 0 {
			return fmt.Errorf("empty stream list")
		}

		// Extract PipeWire node ID from first stream
		if stream, ok := streamList[0].([]interface{}); ok && len(stream) > 0 {
			if nodeID, ok := stream[0].(uint32); ok {
				result.PipeWireNode = nodeID
			}
		}

		return nil
	}); err != nil {
		return nil, fmt.Errorf("start response: %w", err)
	}

	// Get PipeWire fd
	var pipewireFD dbus.UnixFD
	err = portal.Call(screenCastIface+".OpenPipeWireRemote", 0, sessionHandle, map[string]dbus.Variant{}).
		Store(&pipewireFD)
	if err != nil {
		return nil, fmt.Errorf("open pipewire remote: %w", err)
	}
	result.PipeWireFD = int(pipewireFD)

	return result, nil
}

// waitPortalResponse waits for a portal Response signal and processes the result.
func waitPortalResponse(ctx context.Context, sigCh chan *dbus.Signal, reqPath dbus.ObjectPath,
	handler func(map[string]dbus.Variant) error) error {

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case sig := <-sigCh:
			if sig.Path != reqPath {
				continue
			}
			if len(sig.Body) < 2 {
				return fmt.Errorf("invalid response signal")
			}

			response, ok := sig.Body[0].(uint32)
			if !ok {
				return fmt.Errorf("invalid response type")
			}
			if response != 0 {
				return fmt.Errorf("portal request failed (response=%d)", response)
			}

			if handler != nil {
				results, ok := sig.Body[1].(map[string]dbus.Variant)
				if !ok {
					return fmt.Errorf("invalid results type")
				}
				return handler(results)
			}
			return nil
		}
	}
}
