package wayland

import (
	"log"
	"sync"

	"github.com/rajveermalviya/go-wayland/wayland/client"
)

// Client manages a Wayland connection and discovered globals.
type Client struct {
	Display  *client.Display
	Registry *client.Registry

	mu      sync.Mutex
	globals map[string]globalInfo
}

type globalInfo struct {
	name    uint32
	version uint32
}

// Connect establishes a connection to the Wayland compositor and
// discovers advertised globals via a roundtrip.
func Connect() (*Client, error) {
	display, err := client.Connect("")
	if err != nil {
		return nil, err
	}

	registry, err := display.GetRegistry()
	if err != nil {
		display.Destroy()
		return nil, err
	}

	c := &Client{
		Display:  display,
		Registry: registry,
		globals:  make(map[string]globalInfo),
	}

	registry.SetGlobalHandler(func(event client.RegistryGlobalEvent) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.globals[event.Interface] = globalInfo{
			name:    event.Name,
			version: event.Version,
		}
	})

	// Roundtrip to get all globals
	cb, err := display.Sync()
	if err != nil {
		display.Destroy()
		return nil, err
	}

	done := make(chan struct{})
	cb.SetDoneHandler(func(_ client.CallbackDoneEvent) {
		close(done)
	})

	// Dispatch events until sync callback fires
	go func() {
		for {
			select {
			case <-done:
				return
			default:
				if err := display.Context().Dispatch(); err != nil {
					return
				}
			}
		}
	}()

	<-done
	return c, nil
}

// HasGlobal reports whether a global interface was advertised.
func (c *Client) HasGlobal(iface string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.globals[iface]
	return ok
}

// GlobalVersion returns the version of an advertised global, or 0 if not present.
func (c *Client) GlobalVersion(iface string) uint32 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if g, ok := c.globals[iface]; ok {
		return g.version
	}
	return 0
}

// Globals returns the names of all advertised global interfaces.
func (c *Client) Globals() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	names := make([]string, 0, len(c.globals))
	for k := range c.globals {
		names = append(names, k)
	}
	return names
}

// Close disconnects from the compositor.
func (c *Client) Close() {
	if c.Display != nil {
		if err := c.Display.Destroy(); err != nil {
			log.Printf("wayland: display destroy: %v", err)
		}
		c.Display.Context().Close()
	}
}
