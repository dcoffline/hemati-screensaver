//go:build windows

package main

import (
	"os"
	"strconv"
	"strings"
)

func main() {
	mode := modeFullscreen
	var parentHwnd uintptr
	showConfig := false

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		raw := strings.TrimSpace(args[i])
		if raw == "" {
			continue
		}
		lower := strings.ToLower(raw)
		if strings.HasPrefix(lower, "/") || strings.HasPrefix(lower, "-") {
			flag := lower[1:]
			switch {
			case strings.HasPrefix(flag, "s"):
				mode = modeFullscreen
			case strings.HasPrefix(flag, "w"):
				mode = modeWindowed
			case strings.HasPrefix(flag, "p"):
				mode = modePreview
				parentHwnd = parseHwndArg(flag[1:], args, &i)
			case strings.HasPrefix(flag, "c"):
				showConfig = true
				parentHwnd = parseHwndArg(flag[1:], args, &i)
			}
		}
	}

	if showConfig {
		runConfigDialog(parentHwnd)
		return
	}

	cfg := LoadConfig()
	runScreensaver(mode, parentHwnd, cfg)
}

func parseHwndArg(rest string, args []string, idx *int) uintptr {
	rest = strings.TrimLeft(rest, ":= ")
	if rest == "" && *idx+1 < len(args) {
		next := strings.TrimSpace(args[*idx+1])
		if v, err := strconv.ParseUint(next, 10, 64); err == nil {
			*idx++
			return uintptr(v)
		}
	}
	if rest != "" {
		if v, err := strconv.ParseUint(rest, 10, 64); err == nil {
			return uintptr(v)
		}
	}
	return 0
}
