//go:build windows

package windows

import "testing"

func TestIsShellWindowClass(t *testing.T) {
	for _, class := range []string{
		"Shell_TrayWnd", "shell_secondarytraywnd", "Progman", "WorkerW",
		"TaskSwitcherWnd", "TaskSwitcherOverlayWnd", "TaskListOverlayWnd",
		"ForegroundStaging", "MultitaskingViewFrame",
		"XamlExplorerHostIslandWindow", "#32771",
	} {
		if !isShellWindowClass(class) {
			t.Errorf("isShellWindowClass(%q) = false, want true", class)
		}
	}
	for _, class := range []string{"Chrome_WidgetWin_1", "Notepad", "ApplicationFrameWindow", ""} {
		if isShellWindowClass(class) {
			t.Errorf("isShellWindowClass(%q) = true, want false", class)
		}
	}
}

func TestHasCaptureContent(t *testing.T) {
	if hasCaptureContent(nil) {
		t.Error("nil buffer has content")
	}
	if hasCaptureContent([]byte{0, 0, 0, 0, 0, 0, 0, 0}) {
		t.Error("all-black buffer has content")
	}
	if !hasCaptureContent([]byte{0, 0, 0, 0, 0, 0, 1, 0}) {
		t.Error("non-black pixel was not detected")
	}
}

func TestEnumWindowsProcCollectsNonZeroHandles(t *testing.T) {
	enumWindowsMu.Lock()
	defer enumWindowsMu.Unlock()
	enumWindowsHandles = nil
	if got := enumWindowsProc(0, 0); got != 1 {
		t.Fatalf("enumWindowsProc(0) = %d, want 1", got)
	}
	if got := enumWindowsProc(0x100, 0); got != 1 {
		t.Fatalf("enumWindowsProc(0x100) = %d, want 1", got)
	}
	if got := enumWindowsProc(0x200, 0); got != 1 {
		t.Fatalf("enumWindowsProc(0x200) = %d, want 1", got)
	}
	if len(enumWindowsHandles) != 2 || enumWindowsHandles[0] != 0x100 || enumWindowsHandles[1] != 0x200 {
		t.Fatalf("enumWindowsHandles = %v, want [0x100 0x200]", enumWindowsHandles)
	}
	enumWindowsHandles = nil
}

func TestEnumTopLevelWindowHandles(t *testing.T) {
	// On a live Windows runner, EnumWindows should complete without error and
	// return non-zero handles (at least desktop/shell top-level windows).
	handles := enumTopLevelWindowHandles()
	if len(handles) == 0 {
		t.Fatal("enumTopLevelWindowHandles() returned 0 handles on Windows")
	}
	for i, h := range handles {
		if h == 0 {
			t.Fatalf("handles[%d] = 0, want non-zero HWND", i)
		}
	}
}
