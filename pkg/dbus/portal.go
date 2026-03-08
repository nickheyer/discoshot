package dbus

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
)

const (
	portalDest = "org.freedesktop.portal.Desktop"
	portalPath = "/org/freedesktop/portal/desktop"
)

var (
	conn     *dbus.Conn
	connOnce sync.Once
	connErr  error
)

// SessionBus returns a shared session bus connection.
func SessionBus() (*dbus.Conn, error) {
	connOnce.Do(func() {
		conn, connErr = dbus.SessionBus()
	})
	return conn, connErr
}

// PortalObject returns the portal D-Bus object.
func PortalObject() (dbus.BusObject, error) {
	bus, err := SessionBus()
	if err != nil {
		return nil, err
	}
	return bus.Object(portalDest, dbus.ObjectPath(portalPath)), nil
}

// SenderName returns the unique bus name formatted for portal request paths.
// D-Bus names like ":1.42" become "1_42".
func SenderName() (string, error) {
	bus, err := SessionBus()
	if err != nil {
		return "", err
	}
	name := bus.Names()[0]
	// Strip leading ":" and replace "." with "_"
	name = strings.TrimPrefix(name, ":")
	name = strings.ReplaceAll(name, ".", "_")
	return name, nil
}

// RequestToken generates a unique token for portal request/session matching.
func RequestToken() string {
	b := make([]byte, 8)
	rand.Read(b)
	return "discoshot_" + hex.EncodeToString(b)
}

// RequestPath returns the expected D-Bus path for a portal request.
func RequestPath(token string) (dbus.ObjectPath, error) {
	sender, err := SenderName()
	if err != nil {
		return "", err
	}
	return dbus.ObjectPath(fmt.Sprintf("/org/freedesktop/portal/desktop/request/%s/%s", sender, token)), nil
}

// HandleToken returns the portal handle_token option.
func HandleToken(token string) map[string]dbus.Variant {
	return map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(token),
	}
}

// AppID returns the application ID for portal requests.
func AppID() string {
	// When running outside a sandbox, use empty string
	if os.Getenv("FLATPAK_ID") != "" {
		return os.Getenv("FLATPAK_ID")
	}
	return ""
}
