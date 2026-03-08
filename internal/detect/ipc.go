package detect

import (
	"encoding/json"
	"log"
	"os/exec"
	"strconv"
	"strings"
)

// trySwayOutputs queries sway IPC for output information.
func trySwayOutputs() []OutputInfo {
	out, err := exec.Command("swaymsg", "-t", "get_outputs", "--raw").Output()
	if err != nil {
		return nil
	}

	var swayOutputs []struct {
		Name   string `json:"name"`
		Rect   struct {
			X      int `json:"x"`
			Y      int `json:"y"`
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"rect"`
		Scale   float64 `json:"scale"`
		Active  bool    `json:"active"`
	}

	if err := json.Unmarshal(out, &swayOutputs); err != nil {
		log.Printf("detect: parse sway outputs: %v", err)
		return nil
	}

	var outputs []OutputInfo
	for _, so := range swayOutputs {
		if !so.Active {
			continue
		}
		outputs = append(outputs, OutputInfo{
			Name:   so.Name,
			X:      so.Rect.X,
			Y:      so.Rect.Y,
			Width:  so.Rect.Width,
			Height: so.Rect.Height,
			Scale:  so.Scale,
		})
	}

	return outputs
}

// tryHyprlandOutputs queries Hyprland IPC for output information.
func tryHyprlandOutputs() []OutputInfo {
	out, err := exec.Command("hyprctl", "monitors", "-j").Output()
	if err != nil {
		return nil
	}

	var monitors []struct {
		Name   string  `json:"name"`
		X      int     `json:"x"`
		Y      int     `json:"y"`
		Width  int     `json:"width"`
		Height int     `json:"height"`
		Scale  float64 `json:"scale"`
	}

	if err := json.Unmarshal(out, &monitors); err != nil {
		log.Printf("detect: parse hyprland monitors: %v", err)
		return nil
	}

	var outputs []OutputInfo
	for _, m := range monitors {
		s := m.Scale
		if s == 0 {
			s = 1.0
		}
		outputs = append(outputs, OutputInfo{
			Name:   m.Name,
			X:      m.X,
			Y:      m.Y,
			Width:  m.Width,
			Height: m.Height,
			Scale:  s,
		})
	}

	return outputs
}

// tryWlrRandr uses wlr-randr as a fallback for wlroots compositors.
func tryWlrRandr() []OutputInfo {
	out, err := exec.Command("wlr-randr").Output()
	if err != nil {
		return nil
	}

	var outputs []OutputInfo
	var current *OutputInfo

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Output lines start without indentation
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && strings.Contains(line, "(") {
			if current != nil {
				outputs = append(outputs, *current)
			}
			name := strings.Fields(line)[0]
			current = &OutputInfo{Name: name, Scale: 1.0}
		}

		if current != nil && strings.Contains(line, "current") {
			// Parse resolution like "1920x1080 px, current"
			parts := strings.Fields(line)
			if len(parts) > 0 {
				res := strings.Split(parts[0], "x")
				if len(res) == 2 {
					current.Width, _ = strconv.Atoi(res[0])
					current.Height, _ = strconv.Atoi(res[1])
				}
			}
		}
	}

	if current != nil {
		outputs = append(outputs, *current)
	}

	return outputs
}
