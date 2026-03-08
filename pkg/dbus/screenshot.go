package dbus

import (
	"context"
	"fmt"

	"github.com/godbus/dbus/v5"
)

const screenshotIface = "org.freedesktop.portal.Screenshot"

// PortalScreenshot captures a screenshot via the XDG Desktop Portal.
// It returns the URI of the saved screenshot file (typically file:///...).
func PortalScreenshot(ctx context.Context, interactive bool) (string, error) {
	bus, err := SessionBus()
	if err != nil {
		return "", fmt.Errorf("dbus connect: %w", err)
	}

	portal, err := PortalObject()
	if err != nil {
		return "", fmt.Errorf("portal object: %w", err)
	}

	token := RequestToken()
	reqPath, err := RequestPath(token)
	if err != nil {
		return "", fmt.Errorf("request path: %w", err)
	}

	// Subscribe to the Response signal before making the request
	sigCh := make(chan *dbus.Signal, 1)
	bus.Signal(sigCh)
	defer bus.RemoveSignal(sigCh)

	matchRule := fmt.Sprintf("type='signal',sender='%s',interface='org.freedesktop.portal.Request',member='Response',path='%s'",
		portalDest, reqPath)
	bus.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, matchRule)
	defer bus.BusObject().Call("org.freedesktop.DBus.RemoveMatch", 0, matchRule)

	// Build options
	opts := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(token),
		"modal":        dbus.MakeVariant(false),
		"interactive":  dbus.MakeVariant(interactive),
	}

	// Call Screenshot
	call := portal.Call(screenshotIface+".Screenshot", 0, AppID(), opts)
	if call.Err != nil {
		return "", fmt.Errorf("screenshot call: %w", call.Err)
	}

	// Wait for Response signal
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case sig := <-sigCh:
			if sig.Path != reqPath {
				continue
			}
			if len(sig.Body) < 2 {
				return "", fmt.Errorf("invalid response signal")
			}

			response, ok := sig.Body[0].(uint32)
			if !ok {
				return "", fmt.Errorf("invalid response type")
			}
			if response != 0 {
				return "", fmt.Errorf("screenshot cancelled by user (response=%d)", response)
			}

			results, ok := sig.Body[1].(map[string]dbus.Variant)
			if !ok {
				return "", fmt.Errorf("invalid results type")
			}

			uri, ok := results["uri"]
			if !ok {
				return "", fmt.Errorf("no uri in response")
			}

			return uri.Value().(string), nil
		}
	}
}
