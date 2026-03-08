package detect

import (
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// enumerateX11Outputs uses xrandr to list connected displays.
func enumerateX11Outputs() []OutputInfo {
	out, err := exec.Command("xrandr", "--query").Output()
	if err != nil {
		log.Printf("detect: xrandr: %v", err)
		return []OutputInfo{{Name: "default", Width: 1920, Height: 1080, Scale: 1.0}}
	}

	return parseXrandrOutput(string(out))
}

// parseXrandrOutput parses xrandr --query output to extract connected outputs.
var xrandrConnectedRe = regexp.MustCompile(
	`^(\S+)\s+connected\s+(?:primary\s+)?(\d+)x(\d+)\+(\d+)\+(\d+)`,
)

func parseXrandrOutput(output string) []OutputInfo {
	var outputs []OutputInfo

	for _, line := range strings.Split(output, "\n") {
		m := xrandrConnectedRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		w, _ := strconv.Atoi(m[2])
		h, _ := strconv.Atoi(m[3])
		x, _ := strconv.Atoi(m[4])
		y, _ := strconv.Atoi(m[5])

		outputs = append(outputs, OutputInfo{
			Name:   m[1],
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
			Scale:  1.0,
		})
	}

	if len(outputs) == 0 {
		return []OutputInfo{{Name: "default", Width: 1920, Height: 1080, Scale: 1.0}}
	}

	return outputs
}
