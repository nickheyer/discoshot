package tray

import (
	"fmt"
	"log"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
)

const (
	sniDest     = "org.kde.StatusNotifierItem"
	sniPath     = "/StatusNotifierItem"
	sniIface    = "org.kde.StatusNotifierItem"
	watcherDest = "org.kde.StatusNotifierWatcher"
	watcherPath = "/StatusNotifierWatcher"
)

// TrayItem represents a system tray icon using the StatusNotifierItem protocol.
type TrayItem struct {
	conn    *dbus.Conn
	name    string
	menu    *Menu
	onClick func(action string)
}

// Menu represents the dbusmenu for the tray item.
type Menu struct {
	Items []MenuItem
}

// MenuItem represents a single menu entry.
type MenuItem struct {
	ID      int32
	Label   string
	Action  string
	Enabled bool
}

// NewTrayItem creates and registers a StatusNotifierItem on the session bus.
func NewTrayItem(onClick func(action string)) (*TrayItem, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, fmt.Errorf("session bus: %w", err)
	}

	t := &TrayItem{
		conn:    conn,
		onClick: onClick,
		menu: &Menu{
			Items: []MenuItem{
				{ID: 1, Label: "Show Window", Action: "show_window", Enabled: true},
				{ID: 0, Label: "", Action: "", Enabled: false}, // separator
				{ID: 2, Label: "Screenshot", Action: "screenshot", Enabled: true},
				{ID: 3, Label: "Region Capture", Action: "region", Enabled: true},
				{ID: 4, Label: "Record Screen", Action: "record", Enabled: true},
				{ID: 5, Label: "Record Region", Action: "record_region", Enabled: true},
				{ID: 0, Label: "", Action: "", Enabled: false}, // separator
				{ID: 6, Label: "Settings", Action: "settings", Enabled: true},
				{ID: 7, Label: "Quit", Action: "quit", Enabled: true},
			},
		},
	}

	// Request a unique name on the bus
	reply, err := conn.RequestName("org.discoshot.StatusNotifierItem",
		dbus.NameFlagDoNotQueue)
	if err != nil {
		return nil, fmt.Errorf("request name: %w", err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return nil, fmt.Errorf("name already taken")
	}
	t.name = conn.Names()[0]

	// Export the SNI object
	conn.Export(t, sniPath, sniIface)
	conn.Export(t, "/MenuBar", "com.canonical.dbusmenu")

	// Export introspection
	node := introspect.Node{
		Name: sniPath,
		Interfaces: []introspect.Interface{
			{
				Name: sniIface,
				Properties: []introspect.Property{
					{Name: "Category", Type: "s", Access: "read"},
					{Name: "Id", Type: "s", Access: "read"},
					{Name: "Title", Type: "s", Access: "read"},
					{Name: "Status", Type: "s", Access: "read"},
					{Name: "IconName", Type: "s", Access: "read"},
					{Name: "Menu", Type: "o", Access: "read"},
				},
				Methods: []introspect.Method{
					{Name: "Activate", Args: []introspect.Arg{
						{Name: "x", Type: "i", Direction: "in"},
						{Name: "y", Type: "i", Direction: "in"},
					}},
					{Name: "SecondaryActivate", Args: []introspect.Arg{
						{Name: "x", Type: "i", Direction: "in"},
						{Name: "y", Type: "i", Direction: "in"},
					}},
				},
			},
		},
	}
	conn.Export(introspect.NewIntrospectable(&node), sniPath,
		"org.freedesktop.DBus.Introspectable")

	// Register with the StatusNotifierWatcher
	obj := conn.Object(watcherDest, dbus.ObjectPath(watcherPath))
	call := obj.Call("org.kde.StatusNotifierWatcher.RegisterStatusNotifierItem", 0,
		t.name+sniPath)
	if call.Err != nil {
		log.Printf("tray: watcher registration failed: %v (tray may not appear)", call.Err)
	}

	return t, nil
}

// D-Bus property getters (called via D-Bus)
func (t *TrayItem) Get(iface, prop string) (dbus.Variant, *dbus.Error) {
	switch prop {
	case "Category":
		return dbus.MakeVariant("ApplicationStatus"), nil
	case "Id":
		return dbus.MakeVariant("discoshot"), nil
	case "Title":
		return dbus.MakeVariant("Discoshot"), nil
	case "Status":
		return dbus.MakeVariant("Active"), nil
	case "IconName":
		return dbus.MakeVariant("camera-photo"), nil
	case "Menu":
		return dbus.MakeVariant(dbus.ObjectPath("/MenuBar")), nil
	default:
		return dbus.Variant{}, nil
	}
}

func (t *TrayItem) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	return map[string]dbus.Variant{
		"Category": dbus.MakeVariant("ApplicationStatus"),
		"Id":       dbus.MakeVariant("discoshot"),
		"Title":    dbus.MakeVariant("Discoshot"),
		"Status":   dbus.MakeVariant("Active"),
		"IconName": dbus.MakeVariant("camera-photo"),
		"Menu":     dbus.MakeVariant(dbus.ObjectPath("/MenuBar")),
	}, nil
}

func (t *TrayItem) Set(iface, prop string, value dbus.Variant) *dbus.Error {
	return nil
}

// Activate is called when the tray icon is clicked.
func (t *TrayItem) Activate(x, y int32) *dbus.Error {
	if t.onClick != nil {
		t.onClick("show_window")
	}
	return nil
}

// SecondaryActivate is called on secondary click.
func (t *TrayItem) SecondaryActivate(x, y int32) *dbus.Error {
	if t.onClick != nil {
		t.onClick("region")
	}
	return nil
}

// Close removes the tray icon.
func (t *TrayItem) Close() error {
	if t.conn != nil {
		t.conn.ReleaseName("org.discoshot.StatusNotifierItem")
	}
	return nil
}
