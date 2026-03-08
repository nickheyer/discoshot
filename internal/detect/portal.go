package detect

import (
	"log"
	"os/exec"
	"strings"
)

// probePortals checks which XDG Desktop Portal interfaces are available
// by introspecting the D-Bus session bus.
func probePortals(env *Environment) {
	// Check if the portal service is running / activatable
	if !dbusHasInterface("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop", "org.freedesktop.portal.Screenshot") {
		// Try to see if the portal is at least available
		env.HasPortalScreenshot = dbusNameExists("org.freedesktop.portal.Desktop")
		if env.HasPortalScreenshot {
			// If the name exists, assume all standard portals are available
			env.HasPortalScreenCast = true
			env.HasPortalShortcuts = true
		}
		return
	}

	env.HasPortalScreenshot = true
	env.HasPortalScreenCast = dbusHasInterface("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop", "org.freedesktop.portal.ScreenCast")
	env.HasPortalShortcuts = dbusHasInterface("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop", "org.freedesktop.portal.GlobalShortcuts")
}

// dbusHasInterface checks if a D-Bus object implements a specific interface
// by calling Introspect and checking for the interface name.
func dbusHasInterface(dest, path, iface string) bool {
	out, err := exec.Command("dbus-send",
		"--session",
		"--print-reply",
		"--dest="+dest,
		path,
		"org.freedesktop.DBus.Introspectable.Introspect",
	).Output()
	if err != nil {
		return false
	}

	return strings.Contains(string(out), iface)
}

// dbusNameExists checks if a D-Bus name is registered or activatable.
func dbusNameExists(name string) bool {
	out, err := exec.Command("dbus-send",
		"--session",
		"--print-reply",
		"--dest=org.freedesktop.DBus",
		"/org/freedesktop/DBus",
		"org.freedesktop.DBus.ListActivatableNames",
	).Output()
	if err != nil {
		log.Printf("detect: dbus list names: %v", err)
		return false
	}

	return strings.Contains(string(out), name)
}
