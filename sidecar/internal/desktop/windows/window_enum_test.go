package windows

import (
	"fmt"
	"testing"

	"github.com/icodehq/icode-dive/sidecar/internal/desktop"
)

func TestIsUsableApplicationWindow(t *testing.T) {
	const ownPID uint32 = 4200
	valid := desktop.WindowInfo{
		ID:          "0x804DC",
		Title:       "GitHub - Google Chrome",
		ProcessID:   7288,
		ProcessName: "chrome.exe",
		Rect:        desktop.Rect{X: 0, Y: 0, Width: 2560, Height: 1440},
		DPIScale:    1.5,
	}

	if !isUsableApplicationWindow(valid, "Chrome_WidgetWin_1", false, ownPID) {
		t.Fatal("expected normal Chrome window to be usable")
	}

	cases := []struct {
		name      string
		info      desktop.WindowInfo
		className string
		cloaked   bool
		ownPID    uint32
	}{
		{
			name:      "own process excluded",
			info:      desktop.WindowInfo{Title: "iCode Dive", ProcessID: ownPID, Rect: desktop.Rect{Width: 400, Height: 120}},
			className: "Chrome_WidgetWin_1",
			ownPID:    ownPID,
		},
		{
			name:      "cloaked window excluded",
			info:      valid,
			className: "ApplicationFrameWindow",
			cloaked:   true,
			ownPID:    ownPID,
		},
		{
			name:      "shell window excluded",
			info:      valid,
			className: "Shell_TrayWnd",
			ownPID:    ownPID,
		},
		{
			name:      "empty title excluded",
			info:      desktop.WindowInfo{Title: "   ", ProcessID: 7288, Rect: desktop.Rect{Width: 800, Height: 600}},
			className: "Chrome_WidgetWin_1",
			ownPID:    ownPID,
		},
		{
			name:      "narrow window excluded",
			info:      desktop.WindowInfo{Title: "Tiny", ProcessID: 7288, Rect: desktop.Rect{Width: 159, Height: 600}},
			className: "Chrome_WidgetWin_1",
			ownPID:    ownPID,
		},
		{
			name:      "short window excluded",
			info:      desktop.WindowInfo{Title: "Tiny", ProcessID: 7288, Rect: desktop.Rect{Width: 800, Height: 89}},
			className: "Chrome_WidgetWin_1",
			ownPID:    ownPID,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if isUsableApplicationWindow(tc.info, tc.className, tc.cloaked, tc.ownPID) {
				t.Fatalf("expected %s to be rejected", tc.name)
			}
		})
	}

	// Minimum accepted dimensions (160x90) and ownPID == 0 (no exclusion).
	minWindow := desktop.WindowInfo{
		Title:     "Small Tool",
		ProcessID: ownPID,
		Rect:      desktop.Rect{Width: minFallbackWidth, Height: minFallbackHeight},
	}
	if !isUsableApplicationWindow(minWindow, "CustomWnd", false, 0) {
		t.Fatal("expected minimum-size window with ownPID=0 to be usable")
	}
}

func TestCollectUsableWindowsPreservesZOrderAndSkipsUnusable(t *testing.T) {
	const ownPID uint32 = 1001

	type fakeWindow struct {
		info      desktop.WindowInfo
		className string
		cloaked   bool
		err       bool
	}

	// Simulates a Windows 11 desktop where Dive's own always-on-top bar,
	// a cloaked UWP window, a transient/destroyed handle, and a shell surface
	// sit above the user's real application windows in Z-order.
	windowsByHandle := map[uintptr]fakeWindow{
		0x100: {
			info:      desktop.WindowInfo{ID: "0x100", Title: "Dive Bar", ProcessID: ownPID, Rect: desktop.Rect{Width: 420, Height: 120}},
			className: "Chrome_WidgetWin_1",
		},
		0x200: {
			info:      desktop.WindowInfo{ID: "0x200", Title: "Settings", ProcessID: 2002, Rect: desktop.Rect{Width: 1200, Height: 800}},
			className: "ApplicationFrameWindow",
			cloaked:   true,
		},
		0x300: {err: true}, // invisible / minimized / destroyed
		0x400: {
			info:      desktop.WindowInfo{ID: "0x400", Title: "Taskbar", ProcessID: 3003, Rect: desktop.Rect{Width: 2560, Height: 100}},
			className: "Shell_TrayWnd",
		},
		0x804DC: {
			info:      desktop.WindowInfo{ID: "0x804DC", Title: "GitHub - Google Chrome", ProcessID: 7288, ProcessName: "chrome.exe", Rect: desktop.Rect{Width: 2560, Height: 1440}},
			className: "Chrome_WidgetWin_1",
		},
		0x90500: {
			info:      desktop.WindowInfo{ID: "0x90500", Title: "Workspace", ProcessID: 8100, ProcessName: "app.exe", Rect: desktop.Rect{Width: 1296, Height: 828}},
			className: "Chrome_WidgetWin_1",
		},
	}

	handles := []uintptr{0, 0x100, 0x200, 0x300, 0x400, 0x804DC, 0x90500}
	inspect := func(hwnd uintptr) (desktop.WindowInfo, bool) {
		w, ok := windowsByHandle[hwnd]
		if !ok || w.err {
			return desktop.WindowInfo{}, false
		}
		if !isUsableApplicationWindow(w.info, w.className, w.cloaked, ownPID) {
			return desktop.WindowInfo{}, false
		}
		return w.info, true
	}

	// Fallback lookup (limit 1) finds the topmost usable app window (Chrome).
	fbHandles, fbInfos := collectUsableWindows(handles, 1, inspect)
	if len(fbHandles) != 1 || fbHandles[0] != 0x804DC {
		t.Fatalf("fallback handles = %v, want [0x804DC]", fbHandles)
	}
	if len(fbInfos) != 1 || fbInfos[0].Title != "GitHub - Google Chrome" {
		t.Fatalf("fallback info = %+v, want Chrome", fbInfos)
	}

	// Full listing returns both usable windows in Z-order.
	listHandles, listInfos := collectUsableWindows(handles, maxListedWindows, inspect)
	if len(listHandles) != 2 || listHandles[0] != 0x804DC || listHandles[1] != 0x90500 {
		t.Fatalf("listed handles = %v, want [0x804DC 0x90500]", listHandles)
	}
	if len(listInfos) != 2 || listInfos[1].Title != "Workspace" {
		t.Fatalf("listed infos = %+v", listInfos)
	}
}

func TestCollectUsableWindowsRespectsLimitAndReturnsNonNilEmpty(t *testing.T) {
	emptyHandles, emptyInfos := collectUsableWindows(nil, maxListedWindows, func(uintptr) (desktop.WindowInfo, bool) {
		return desktop.WindowInfo{}, false
	})
	if emptyHandles == nil || len(emptyHandles) != 0 {
		t.Fatalf("expected non-nil empty handles, got %#v", emptyHandles)
	}
	if emptyInfos == nil || len(emptyInfos) != 0 {
		t.Fatalf("expected non-nil empty infos, got %#v", emptyInfos)
	}

	handles := make([]uintptr, 0, 70)
	for i := 1; i <= 70; i++ {
		handles = append(handles, uintptr(i))
	}
	inspected := 0
	_, infos := collectUsableWindows(handles, maxListedWindows, func(hwnd uintptr) (desktop.WindowInfo, bool) {
		inspected++
		return desktop.WindowInfo{
			ID:        fmt.Sprintf("0x%X", hwnd),
			Title:     fmt.Sprintf("Window %d", hwnd),
			ProcessID: uint32(1000 + hwnd),
			Rect:      desktop.Rect{Width: 800, Height: 600},
		}, true
	})
	if len(infos) != maxListedWindows {
		t.Fatalf("len(infos) = %d, want %d", len(infos), maxListedWindows)
	}
	if inspected != maxListedWindows {
		t.Fatalf("inspected = %d, want %d (early stop at limit)", inspected, maxListedWindows)
	}
}
