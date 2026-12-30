package windows

import (
	"strings"

	"github.com/icodehq/icode-dive/sidecar/internal/desktop"
)

const (
	maxListedWindows  = 50
	minFallbackWidth  = 160
	minFallbackHeight = 90
)

func isShellWindowClass(className string) bool {
	switch strings.ToLower(strings.TrimSpace(className)) {
	case "shell_traywnd", "shell_secondarytraywnd", "progman", "workerw",
		"tasklistthumbnailwnd", "tasklistoverlaywnd", "foregroundstaging",
		"taskswitcherwnd", "taskswitcheroverlaywnd", "multitaskingviewframe",
		"xamlexplorerhostislandwindow", "#32771":
		return true
	default:
		return false
	}
}

func isUsableApplicationWindow(info desktop.WindowInfo, className string, cloaked bool, ownPID uint32) bool {
	if cloaked || isShellWindowClass(className) {
		return false
	}
	if ownPID != 0 && info.ProcessID == ownPID {
		return false
	}
	if strings.TrimSpace(info.Title) == "" || info.Rect.Width < minFallbackWidth || info.Rect.Height < minFallbackHeight {
		return false
	}
	return true
}

// collectUsableWindows filters top-level window handles in Z-order using
// inspect and returns up to limit usable application windows. A limit <= 0
// collects all matching windows.
func collectUsableWindows(
	handles []uintptr,
	limit int,
	inspect func(hwnd uintptr) (desktop.WindowInfo, bool),
) ([]uintptr, []desktop.WindowInfo) {
	capHint := len(handles)
	if limit > 0 && capHint > limit {
		capHint = limit
	}
	matchedHandles := make([]uintptr, 0, capHint)
	matchedInfo := make([]desktop.WindowInfo, 0, capHint)
	for _, hwnd := range handles {
		if hwnd == 0 {
			continue
		}
		if info, ok := inspect(hwnd); ok {
			matchedHandles = append(matchedHandles, hwnd)
			matchedInfo = append(matchedInfo, info)
			if limit > 0 && len(matchedInfo) >= limit {
				break
			}
		}
	}
	return matchedHandles, matchedInfo
}
