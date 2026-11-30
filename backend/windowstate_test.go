package backend

import "testing"

// The monitor loop calls mainWindowOf every 2s per running server. The Go
// runtime has a fixed pool of 2000 Windows callback slots and never frees them,
// so a callback registered per call killed the app after ~2000 calls with
// "fatal error: too many callback functions". This must survive well past that.
func TestMainWindowOfDoesNotExhaustCallbacks(t *testing.T) {
	for i := 0; i < 2500; i++ {
		if hwnd := mainWindowOf(0); hwnd != 0 {
			t.Fatalf("call %d: expected no window for pid 0, got %#x", i, hwnd)
		}
	}
}
