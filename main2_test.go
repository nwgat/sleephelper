package main

import (
	"bytes"
	"image/color"
	"image/png"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestMIBStructLayout(t *testing.T) {
	var row MIB_IF_ROW2
	var tbl MIB_IF_TABLE2
	if got := unsafe.Sizeof(row); got != 1352 {
		t.Fatalf("sizeof(MIB_IF_ROW2) = %d, want 1352", got)
	}
	if got := unsafe.Offsetof(tbl.Table); got != 8 {
		t.Fatalf("offsetof(MIB_IF_TABLE2.Table) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(row.Type); got != 1128 {
		t.Fatalf("offsetof(Type) = %d, want 1128", got)
	}
	if got := unsafe.Offsetof(row.InterfaceAndOperStatusFlags); got != 1152 {
		t.Fatalf("offsetof(Flags) = %d, want 1152", got)
	}
	if got := unsafe.Offsetof(row.OperStatus); got != 1156 {
		t.Fatalf("offsetof(OperStatus) = %d, want 1156", got)
	}
	if got := unsafe.Offsetof(row.InOctets); got != 1208 {
		t.Fatalf("offsetof(InOctets) = %d, want 1208", got)
	}
	if got := unsafe.Offsetof(row.OutOctets); got != 1280 {
		t.Fatalf("offsetof(OutOctets) = %d, want 1280", got)
	}
}

func TestRawInputStructLayout(t *testing.T) {
	var dev RAWINPUTDEVICE
	var hdr RAWINPUTHEADER
	var mouse RAWMOUSE
	var pkt RAWINPUT_MOUSE
	if got := unsafe.Sizeof(dev); got != 16 {
		t.Fatalf("sizeof(RAWINPUTDEVICE) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(dev.HwndTarget); got != 8 {
		t.Fatalf("offsetof(RAWINPUTDEVICE.HwndTarget) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(hdr); got != 24 {
		t.Fatalf("sizeof(RAWINPUTHEADER) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(mouse); got != 24 {
		t.Fatalf("sizeof(RAWMOUSE) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(pkt.Mouse); got != 24 {
		t.Fatalf("offsetof(RAWINPUT_MOUSE.Mouse) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(mouse.UsButtonFlags); got != 4 {
		t.Fatalf("offsetof(RAWMOUSE.UsButtonFlags) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(mouse.LLastX); got != 12 {
		t.Fatalf("offsetof(RAWMOUSE.LLastX) = %d, want 12", got)
	}
	if got := unsafe.Offsetof(mouse.LLastY); got != 16 {
		t.Fatalf("offsetof(RAWMOUSE.LLastY) = %d, want 16", got)
	}
}

func TestReadPhysicalNetBytesAndTracker(t *testing.T) {
	m, err := readPhysicalNetBytes()
	if err != nil {
		t.Fatalf("readPhysicalNetBytes failed: %v", err)
	}
	t.Logf("Detected %d active physical interface(s): %v", len(m), m)

	tracker := newNetworkTracker()
	if _, ok := tracker.Sample(); ok {
		t.Fatalf("first Sample() should initialize baseline and return ok=false")
	}
	time.Sleep(150 * time.Millisecond)
	rate, ok := tracker.Sample()
	if !ok {
		t.Fatalf("second Sample() failed")
	}
	if rate < 0 {
		t.Fatalf("negative network rate: %f", rate)
	}
	t.Logf("Measured physical network rate: %.2f KB/s", rate)
}

func TestTrayIconPNG(t *testing.T) {
	data := makeTrayIconPNG(color.RGBA{R: 226, G: 232, B: 240, A: 255})
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.Decode failed: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != 32 || b.Dy() != 32 {
		t.Fatalf("icon dimensions = %dx%d, want 32x32", b.Dx(), b.Dy())
	}
}

func TestSetThreadExecutionState(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	prev, _, _ := setThreadExecutionState.Call(uintptr(ES_CONTINUOUS | ES_SYSTEM_REQUIRED))
	if prev == 0 {
		t.Fatalf("SetThreadExecutionState(ES_CONTINUOUS | ES_SYSTEM_REQUIRED) returned 0")
	}
	prev2, _, _ := setThreadExecutionState.Call(uintptr(ES_CONTINUOUS))
	if prev2 == 0 {
		t.Fatalf("SetThreadExecutionState(ES_CONTINUOUS) returned 0")
	}
}

func TestEfficiencyMode(t *testing.T) {
	var st PROCESS_POWER_THROTTLING_STATE
	if got := unsafe.Sizeof(st); got != 12 {
		t.Fatalf("sizeof(PROCESS_POWER_THROTTLING_STATE) = %d, want 12", got)
	}
	enableEfficiencyMode()
}

func TestLoadConfigDefaults(t *testing.T) {
	t.Chdir(t.TempDir())
	loadConfig()
	configLock.RLock()
	defer configLock.RUnlock()

	if !cfg.PreventSleepOnNetwork {
		t.Fatalf("expected PreventSleepOnNetwork default true")
	}
	if cfg.NetworkThresholdKBps != 50 {
		t.Fatalf("expected NetworkThresholdKBps default 50, got %d", cfg.NetworkThresholdKBps)
	}
	if cfg.DelayLidHibernateOnNetwork {
		t.Fatalf("expected DelayLidHibernateOnNetwork default false")
	}
}
