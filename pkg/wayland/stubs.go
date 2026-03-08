package wayland

import "github.com/rajveermalviya/go-wayland/wayland/client"

// ExtForeignToplevelHandleV1 is a stub for the ext-foreign-toplevel-list protocol.
// The full implementation would require generating bindings from ext-foreign-toplevel-list-v1.xml.
// We only need this type to satisfy the ext-image-capture-source generated code;
// toplevel capture is not used for screenshot functionality.
type ExtForeignToplevelHandleV1 struct {
	client.BaseProxy
}
