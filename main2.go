package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/gogpu/systray"
	"golang.org/x/sys/windows/registry"
)

// --- Win32 Constants ---
const (
	// Power & Monitor
	WM_POWERBROADCAST           = 0x0218
	PBT_POWERSETTINGCHANGE      = 0x8013
	PBT_APMRESUMESUSPEND        = 0x0007
	PBT_APMPOWERSTATUSCHANGE    = 0x000A
	PBT_APMRESUMEAUTOMATIC      = 0x0012
	DEVICE_NOTIFY_WINDOW_HANDLE = 0

	// Windows Efficiency Mode (EcoQoS)
	ProcessPowerThrottling                          = 4
	PROCESS_POWER_THROTTLING_CURRENT_VERSION        = 1
	PROCESS_POWER_THROTTLING_EXECUTION_SPEED        = 0x1
	PROCESS_POWER_THROTTLING_IGNORE_TIMER_RESOLUTION = 0x4

	HWND_BROADCAST  = 0xFFFF
	WM_SYSCOMMAND   = 0x0112
	SC_MONITORPOWER = 0xF170
	MONITOR_OFF     = 2

	ES_CONTINUOUS       = 0x80000000
	ES_SYSTEM_REQUIRED  = 0x00000001
	ES_DISPLAY_REQUIRED = 0x00000002

	// Raw Input (Mouse + Keyboard)
	HID_USAGE_PAGE_GENERIC     = 0x01
	HID_USAGE_GENERIC_MOUSE    = 0x02
	HID_USAGE_GENERIC_KEYBOARD = 0x06
	RIDEV_REMOVE               = 0x00000001
	RIDEV_INPUTSINK            = 0x00000100
	RID_INPUT                  = 0x10000003
	RIM_TYPEMOUSE              = 0
	RIM_TYPEKEYBOARD           = 1

	// Window Messages
	WM_DESTROY        = 0x0002
	WM_CLOSE          = 0x0010
	WM_SETCURSOR      = 0x0020
	WM_SETFONT        = 0x0030
	WM_INPUT          = 0x00FF
	WM_KEYDOWN        = 0x0100
	WM_KEYUP          = 0x0101
	WM_CHAR           = 0x0102
	WM_SYSKEYDOWN     = 0x0104
	WM_COMMAND        = 0x0111
	WM_TIMER          = 0x0113
	WM_CTLCOLORSTATIC = 0x0138
	WM_MOUSEMOVE      = 0x0200
	WM_LBUTTONDOWN    = 0x0201
	WM_RBUTTONDOWN    = 0x0204
	WM_MBUTTONDOWN    = 0x0207
	WM_MOUSEWHEEL     = 0x020A
	WM_XBUTTONDOWN    = 0x020B
	WM_MOUSEHWHEEL    = 0x020E
	WM_APP            = 0x8000

	WM_APP_ADAPTERS_LOADED     = WM_APP + 1
	WM_APP_SET_RAW_INPUT       = WM_APP + 2
	WM_APP_POWER_STATES_LOADED = WM_APP + 3

	// Window Styles
	WS_OVERLAPPED  = 0x00000000
	WS_POPUP       = 0x80000000
	WS_CHILD       = 0x40000000
	WS_VISIBLE     = 0x10000000
	WS_BORDER      = 0x00800000
	WS_CAPTION     = 0x00C00000
	WS_SYSMENU     = 0x00080000
	WS_MINIMIZEBOX = 0x00020000
	WS_VSCROLL     = 0x00200000
	WS_TABSTOP     = 0x00010000

	WS_EX_TOPMOST    = 0x00000008
	WS_EX_TOOLWINDOW = 0x00000080
	WS_EX_CLIENTEDGE = 0x00000200

	// Control Styles & Messages
	SS_LEFT        = 0x00000000
	SS_CENTER      = 0x00000001
	SS_RIGHT       = 0x00000002
	SS_CENTERIMAGE = 0x00000200

	ES_AUTOHSCROLL = 0x0080

	BS_PUSHBUTTON    = 0x00000000
	BS_DEFPUSHBUTTON = 0x00000001
	BS_AUTOCHECKBOX  = 0x00000003
	BM_GETCHECK      = 0x00F0
	BM_SETCHECK      = 0x00F1
	BST_UNCHECKED    = 0
	BST_CHECKED      = 1
	BN_CLICKED       = 0

	CBS_DROPDOWNLIST = 0x0003
	CB_ADDSTRING     = 0x0143
	CB_RESETCONTENT  = 0x014B
	CB_SETCURSEL     = 0x014E
	CB_GETCURSEL     = 0x0147
	CB_GETLBTEXT     = 0x0148
	CB_GETLBTEXTLEN  = 0x0149
	CB_ERR           = ^uintptr(0)

	// ShowWindow / System Metrics / Colors / GDI
	SW_SHOW    = 5
	SW_RESTORE = 9

	SM_CXSCREEN        = 0
	SM_CYSCREEN        = 1
	SM_XVIRTUALSCREEN  = 76
	SM_YVIRTUALSCREEN  = 77
	SM_CXVIRTUALSCREEN = 78
	SM_CYVIRTUALSCREEN = 79

	COLOR_BTNFACE = 15
	BLACK_BRUSH   = 4
	TRANSPARENT   = 1

	IDC_ARROW = 32512

	FW_NORMAL         = 400
	FW_BOLD           = 700
	DEFAULT_CHARSET   = 1
	OUT_DEFAULT_PRECIS = 0
	CLIP_DEFAULT_PRECIS = 0
	CLEARTYPE_QUALITY = 5
	DEFAULT_PITCH     = 0

	DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = ^uintptr(3) // (DPI_AWARENESS_CONTEXT)-4

	// Network Interface Constants (iphlpapi.dll)
	IF_OPER_STATUS_UP          = 1
	IF_TYPE_SOFTWARE_LOOPBACK  = 24
	IF_FLAG_HARDWARE_INTERFACE = 0x01
	IF_FLAG_FILTER_INTERFACE   = 0x02

	// GPU Engine Performance Counters (pdh.dll) & Fullscreen D3D (shell32.dll)
	PDH_MORE_DATA                = 0x800007D2
	PDH_FMT_DOUBLE               = 0x00000200
	PDH_CSTATUS_VALID_DATA       = 0x00000000
	PDH_CSTATUS_NEW_DATA         = 0x00000001
	QUNS_RUNNING_D3D_FULL_SCREEN = 3

	// Standard Dialog IDs
	IDOK     = 1
	IDCANCEL = 2

	// Control IDs for Settings Window
	ctrlIDWifiCombo = 101
	ctrlIDBtCombo   = 102
	ctrlIDStartup   = 120
	ctrlIDLock      = 121
	ctrlIDNetIdle   = 122
	ctrlIDNetLid    = 123
	ctrlIDGpuIdle   = 124
	ctrlIDOpenLog    = 130
	ctrlIDSave       = 131
	ctrlIDApplyPower = 132
)

// --- Lazy load Windows DLLs ---
var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	iphlpapi = syscall.NewLazyDLL("iphlpapi.dll")
	pdh      = syscall.NewLazyDLL("pdh.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	registerClassEx                  = user32.NewProc("RegisterClassExW")
	createWindowEx                   = user32.NewProc("CreateWindowExW")
	destroyWindow                    = user32.NewProc("DestroyWindow")
	defWindowProc                    = user32.NewProc("DefWindowProcW")
	getMessage                       = user32.NewProc("GetMessageW")
	translateMessage                 = user32.NewProc("TranslateMessage")
	dispatchMessage                  = user32.NewProc("DispatchMessageW")
	postQuitMessage                  = user32.NewProc("PostQuitMessage")
	postMessage                      = user32.NewProc("PostMessageW")
	sendMessage                      = user32.NewProc("SendMessageW")
	showWindow                       = user32.NewProc("ShowWindow")
	enableWindow                     = user32.NewProc("EnableWindow")
	updateWindow                     = user32.NewProc("UpdateWindow")
	setForegroundWindow              = user32.NewProc("SetForegroundWindow")
	setCursor                        = user32.NewProc("SetCursor")
	loadCursor                       = user32.NewProc("LoadCursorW")
	getSystemMetrics                 = user32.NewProc("GetSystemMetrics")
	getSysColorBrush                 = user32.NewProc("GetSysColorBrush")
	setWindowText                    = user32.NewProc("SetWindowTextW")
	getWindowTextLength              = user32.NewProc("GetWindowTextLengthW")
	getWindowText                    = user32.NewProc("GetWindowTextW")
	isDialogMessage                  = user32.NewProc("IsDialogMessageW")
	setTimer                         = user32.NewProc("SetTimer")
	killTimer                        = user32.NewProc("KillTimer")
	adjustWindowRectEx               = user32.NewProc("AdjustWindowRectEx")
	setProcessDpiAwarenessContext    = user32.NewProc("SetProcessDpiAwarenessContext")
	setProcessDPIAware               = user32.NewProc("SetProcessDPIAware")
	getDpiForWindow                  = user32.NewProc("GetDpiForWindow")
	registerPowerSettingNotification = user32.NewProc("RegisterPowerSettingNotification")
	lockWorkStation                  = user32.NewProc("LockWorkStation")
	getLastInputInfo                 = user32.NewProc("GetLastInputInfo")
	getCursorPos                     = user32.NewProc("GetCursorPos")
	registerRawInputDevices          = user32.NewProc("RegisterRawInputDevices")
	getRawInputData                  = user32.NewProc("GetRawInputData")

	getModuleHandle         = kernel32.NewProc("GetModuleHandleW")
	getCurrentProcess       = kernel32.NewProc("GetCurrentProcess")
	setProcessInformation   = kernel32.NewProc("SetProcessInformation")
	getTickCount            = kernel32.NewProc("GetTickCount")
	getSystemPowerStatus    = kernel32.NewProc("GetSystemPowerStatus")
	setThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
	rtlMoveMemory           = kernel32.NewProc("RtlMoveMemory")

	getStockObject = gdi32.NewProc("GetStockObject")
	createFont     = gdi32.NewProc("CreateFontW")
	deleteObject   = gdi32.NewProc("DeleteObject")
	setBkMode      = gdi32.NewProc("SetBkMode")

	getIfTable2  = iphlpapi.NewProc("GetIfTable2")
	freeMibTable = iphlpapi.NewProc("FreeMibTable")

	pdhOpenQuery                = pdh.NewProc("PdhOpenQueryW")
	pdhAddEnglishCounter        = pdh.NewProc("PdhAddEnglishCounterW")
	pdhCollectQueryData         = pdh.NewProc("PdhCollectQueryData")
	pdhGetFormattedCounterArray = pdh.NewProc("PdhGetFormattedCounterArrayW")
	pdhCloseQuery               = pdh.NewProc("PdhCloseQuery")

	shQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")
)

// --- Win32 Structs ---
type WNDCLASSEX struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   syscall.Handle
	Icon       syscall.Handle
	Cursor     syscall.Handle
	Background syscall.Handle
	Menu       syscall.Handle
	ClassName  *uint16
	IconSm     syscall.Handle
}

type MSG struct {
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type POINT struct {
	X, Y int32
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

type POWERBROADCAST_SETTING struct {
	PowerSetting syscall.GUID
	DataLength   uint32
	Data         [1]byte
}

type LASTINPUTINFO struct {
	CbSize uint32
	DwTime uint32
}

type RAWINPUTDEVICE struct {
	UsUsagePage uint16
	UsUsage     uint16
	DwFlags     uint32
	HwndTarget  syscall.Handle
}

type RAWINPUTHEADER struct {
	DwType  uint32
	DwSize  uint32
	HDevice syscall.Handle
	WParam  uintptr
}

type RAWMOUSE struct {
	UsFlags            uint16
	_                  uint16
	UsButtonFlags      uint16
	UsButtonData       uint16
	UlRawButtons       uint32
	LLastX             int32
	LLastY             int32
	UlExtraInformation uint32
}

type RAWINPUT_MOUSE struct {
	Header RAWINPUTHEADER
	Mouse  RAWMOUSE
}

type PROCESS_POWER_THROTTLING_STATE struct {
	Version     uint32
	ControlMask uint32
	StateMask   uint32
}

type SYSTEM_POWER_STATUS struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

// MIB_IF_ROW2 matches Windows netioapi.h exactly (1352 bytes on amd64).
type MIB_IF_ROW2 struct {
	InterfaceLuid               uint64
	InterfaceIndex              uint32
	InterfaceGuid               syscall.GUID
	Alias                       [257]uint16
	Description                 [257]uint16
	PhysicalAddressLength       uint32
	PhysicalAddress             [32]byte
	PermanentPhysicalAddress    [32]byte
	Mtu                         uint32
	Type                        uint32
	TunnelType                  uint32
	MediaType                   uint32
	PhysicalMediumType          uint32
	AccessType                  uint32
	DirectionType               uint32
	InterfaceAndOperStatusFlags byte
	_                           [3]byte
	OperStatus                  uint32
	AdminStatus                 uint32
	MediaConnectState           uint32
	NetworkGuid                 syscall.GUID
	ConnectionType              uint32
	_                           uint32
	TransmitLinkSpeed           uint64
	ReceiveLinkSpeed            uint64
	InOctets                    uint64
	InUcastPkts                 uint64
	InNUcastPkts                uint64
	InDiscards                  uint64
	InErrors                    uint64
	InUnknownProtos             uint64
	InUcastOctets               uint64
	InMulticastOctets           uint64
	InBroadcastOctets           uint64
	OutOctets                   uint64
	OutUcastPkts                uint64
	OutNUcastPkts               uint64
	OutDiscards                 uint64
	OutErrors                   uint64
	OutUcastOctets              uint64
	OutMulticastOctets          uint64
	OutBroadcastOctets          uint64
	OutQLen                     uint64
}

type MIB_IF_TABLE2 struct {
	NumEntries uint32
	_          uint32
	Table      [1]MIB_IF_ROW2
}

// PDH_FMT_COUNTERVALUE matches Windows pdh.h (16 bytes on amd64).
type PDH_FMT_COUNTERVALUE struct {
	CStatus     uint32
	_           uint32
	DoubleValue float64
}

// PDH_FMT_COUNTERVALUE_ITEM_W matches Windows pdh.h (24 bytes on amd64).
type PDH_FMT_COUNTERVALUE_ITEM_W struct {
	SzName   *uint16
	FmtValue PDH_FMT_COUNTERVALUE
}

var GUID_LIDSWITCH_STATE_CHANGE = syscall.GUID{
	Data1: 0xBA3E0F4D,
	Data2: 0xB817,
	Data3: 0x4094,
	Data4: [8]byte{0xA2, 0xD1, 0xD5, 0x63, 0x79, 0xE6, 0xA0, 0xF3},
}

// --- Config & State ---
type Config struct {
	EnableDelay                 int    `json:"enable_delay"`
	LidHibernateDelay           int    `json:"lid_hibernate_delay"`
	LidDisplayDelay             int    `json:"lid_display_delay"`
	IdleScreensaverDelay        int    `json:"idle_screensaver_delay"`
	IdleDisplayDelay            int    `json:"idle_display_delay"`
	IdleHibernateDelay          int    `json:"idle_hibernate_delay"`
	IdlePluggedScreensaverDelay int    `json:"idle_plugged_screensaver_delay"`
	IdlePluggedDisplayDelay     int    `json:"idle_plugged_display_delay"`
	IdlePluggedHibernateDelay   int    `json:"idle_plugged_hibernate_delay"`
	WifiDeviceID                string `json:"wifi_device_id"`
	BtDeviceID                  string `json:"bt_device_id"`
	LockOnDisplayOff            bool   `json:"lock_on_display_off"`
	PreventSleepOnNetwork       bool   `json:"prevent_sleep_on_network"`
	NetworkThresholdKBps        int    `json:"network_threshold_kbps"`
	DelayLidHibernateOnNetwork  bool   `json:"delay_lid_hibernate_on_network"`
	PreventSleepOnGPU           bool   `json:"prevent_sleep_on_gpu"`
	GPUThresholdPct             int    `json:"gpu_threshold_percent"`
}

const configFileName = "config.json"
const logFileName = "sleephelper.log"
const taskName = "SleepHelperStartup"

var (
	cfg        Config
	configLock sync.RWMutex

	lastLidState   int32 = -1
	radiosEnabled  bool  = true
	radioStateLock sync.Mutex

	pendingActionCtx    context.Context
	cancelPendingAction context.CancelFunc
	pendingActionLock   sync.Mutex

	lastWakeTime                  time.Time = time.Now()
	lastRealInput                 time.Time = time.Now()
	ignoreInputUntil              time.Time = time.Now()
	idleScreensaverTriggered      bool      = false
	idleDisplayTriggered          bool      = false
	idleHibernateTriggered        bool      = false
	idleScreensaverDeferredLogged bool      = false
	idleDisplayDeferredLogged     bool      = false
	idleHibernateDeferredLogged   bool      = false
	idleLock                      sync.Mutex

	// Network activity state
	netLock             sync.Mutex
	lastNetworkActivity time.Time = time.Now()
	lastNetSampleTime   time.Time
	currentNetRateKBps  float64 = 0
	networkActiveNow    bool    = false
	netResetRequested   bool    = false
	lidWaitingForNet    bool    = false

	// GPU 3D / Video Decode activity state
	gpuLock               sync.Mutex
	lastGPUActivity       time.Time
	lastGPUSampleTime     time.Time
	currentGPU3DPct       float64 = 0
	currentGPUVidPct      float64 = 0
	gpuActiveNow          bool    = false
	gpuResetRequested     bool    = false
	lidWaitingForGPUCount int     = 0

	// Event-driven wakeup channel for adaptive idle monitor
	monitorWakeCh = make(chan struct{}, 1)

	// Hidden Win32 message window handle (for on-demand Raw Input arming/disarming)
	msgHwndLock        sync.RWMutex
	msgHwnd            syscall.Handle
	rawInputArmedState atomic.Bool

	// Screensaver Win32 window state
	ssWinLock        sync.Mutex
	ssClassOnce      sync.Once
	ssActive         bool
	ssCloseRequested bool
	ssHwnd           syscall.Handle
	ssShownTime      time.Time
	ssHasMousePos    bool
	ssInitMouseX     int32
	ssInitMouseY     int32

	// Settings Win32 window state
	settingsWinLock   sync.Mutex
	settingsClassOnce sync.Once
	settingsWinOpen   bool
	settingsHwnd      syscall.Handle
	settingsState     *settingsWindowState
)

func wakeIdleMonitor() {
	select {
	case monitorWakeCh <- struct{}{}:
	default:
	}
}

func setRawInputArmed(armed bool) {
	if rawInputArmedState.Load() == armed {
		return
	}
	msgHwndLock.RLock()
	hwnd := msgHwnd
	msgHwndLock.RUnlock()
	if hwnd == 0 {
		return
	}
	flag := uintptr(0)
	if armed {
		flag = 1
	}
	postMessage.Call(uintptr(hwnd), WM_APP_SET_RAW_INPUT, flag, 0)
}

func isSettingsWindowOpen() bool {
	settingsWinLock.Lock()
	open := settingsWinOpen
	settingsWinLock.Unlock()
	return open
}

// --- Logging ---
func logMsg(format string, a ...interface{}) {
	msg := fmt.Sprintf("[%s] ", time.Now().Format("2006-01-02 15:04:05")) + fmt.Sprintf(format, a...)

	f, err := os.OpenFile(logFileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		_, _ = f.WriteString(msg + "\n")
		_ = f.Close()
	}
}

func openLogFile() {
	f, _ := os.OpenFile(logFileName, os.O_CREATE|os.O_APPEND, 0644)
	if f != nil {
		f.Close()
	}
	exec.Command("notepad.exe", logFileName).Start()
}

// --- Windows Startup Registry Management (Pure Go) ---
func checkStartup() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()

	_, _, err = k.GetStringValue(taskName)
	return err == nil
}

func setStartup(enable bool) {
	exePath, err := os.Executable()
	if err != nil {
		logMsg("Failed to get executable path: %v", err)
		return
	}

	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		logMsg("Failed to open startup registry key: %v", err)
		return
	}
	defer k.Close()

	if enable {
		quotedPath := fmt.Sprintf("\"%s\"", exePath)
		if err := k.SetStringValue(taskName, quotedPath); err != nil {
			logMsg("Failed to enable startup via registry: %v", err)
		} else {
			logMsg("Startup registry key created successfully.")
		}
	} else {
		if err := k.DeleteValue(taskName); err != nil && err != registry.ErrNotExist {
			logMsg("Failed to remove startup registry key: %v", err)
		} else {
			logMsg("Startup registry key removed successfully.")
		}
	}
}

// --- Config Management ---
func loadConfig() {
	configLock.Lock()
	defer configLock.Unlock()

	cfg = Config{
		EnableDelay:                 0,
		LidHibernateDelay:           0,
		LidDisplayDelay:             -1,
		IdleScreensaverDelay:        2,
		IdleDisplayDelay:            5,
		IdleHibernateDelay:          15,
		IdlePluggedScreensaverDelay: 5,
		IdlePluggedDisplayDelay:     15,
		IdlePluggedHibernateDelay:   -1,
		WifiDeviceID:                "VEN_14C3&DEV_0616",
		BtDeviceID:                  "VID_0489&PID_E0F5",
		LockOnDisplayOff:            true,
		PreventSleepOnNetwork:       true,
		NetworkThresholdKBps:        50,
		DelayLidHibernateOnNetwork:  false,
		PreventSleepOnGPU:           true,
		GPUThresholdPct:             5,
	}
	data, err := os.ReadFile(configFileName)
	if err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
}

func saveConfig() {
	configLock.RLock()
	data, err := json.MarshalIndent(cfg, "", "  ")
	configLock.RUnlock()

	if err == nil {
		if writeErr := os.WriteFile(configFileName, data, 0644); writeErr != nil {
			logMsg("Error writing %s: %v", configFileName, writeErr)
		} else {
			logMsg("Settings saved to %s", configFileName)
		}
	} else {
		logMsg("Error saving config.json: %v", err)
	}
	wakeIdleMonitor()
}

// --- Network Usage Monitoring (Pure Go iphlpapi.dll, zero-alloc reuse) ---

type networkTracker struct {
	prevBytes map[uint64]uint64
	currBytes map[uint64]uint64
	lastTime  time.Time
	hasSample bool
}

func newNetworkTracker() *networkTracker {
	return &networkTracker{
		prevBytes: make(map[uint64]uint64, 4),
		currBytes: make(map[uint64]uint64, 4),
	}
}

func (nt *networkTracker) Reset() {
	clear(nt.prevBytes)
	clear(nt.currBytes)
	nt.hasSample = false
}

// readPhysicalNetBytesInto populates dst with 64-bit RX+TX byte counters for all active physical
// network adapters, reusing dst to avoid per-sample heap allocations.
func readPhysicalNetBytesInto(dst map[uint64]uint64) error {
	clear(dst)

	var tablePtr *MIB_IF_TABLE2
	ret, _, _ := getIfTable2.Call(uintptr(unsafe.Pointer(&tablePtr)))
	if ret != 0 || tablePtr == nil {
		return fmt.Errorf("GetIfTable2 failed with code %d", ret)
	}
	defer freeMibTable.Call(uintptr(unsafe.Pointer(tablePtr)))

	rows := unsafe.Slice(&tablePtr.Table[0], tablePtr.NumEntries)
	for i := range rows {
		row := &rows[i]
		if row.OperStatus != IF_OPER_STATUS_UP {
			continue
		}
		if row.Type == IF_TYPE_SOFTWARE_LOOPBACK {
			continue
		}
		isHardware := (row.InterfaceAndOperStatusFlags & IF_FLAG_HARDWARE_INTERFACE) != 0
		isFilter := (row.InterfaceAndOperStatusFlags & IF_FLAG_FILTER_INTERFACE) != 0
		if !isHardware || isFilter {
			continue
		}
		dst[row.InterfaceLuid] = row.InOctets + row.OutOctets
	}
	return nil
}

// readPhysicalNetBytes returns a fresh map of active physical interface byte counters.
func readPhysicalNetBytes() (map[uint64]uint64, error) {
	res := make(map[uint64]uint64, 4)
	if err := readPhysicalNetBytesInto(res); err != nil {
		return nil, err
	}
	return res, nil
}

// Sample computes combined physical RX+TX throughput in KB/s since the previous call.
func (nt *networkTracker) Sample() (float64, bool) {
	if err := readPhysicalNetBytesInto(nt.currBytes); err != nil {
		return 0, false
	}
	now := time.Now()
	if !nt.hasSample {
		nt.prevBytes, nt.currBytes = nt.currBytes, nt.prevBytes
		nt.lastTime = now
		nt.hasSample = true
		return 0, false
	}

	elapsed := now.Sub(nt.lastTime).Seconds()
	if elapsed <= 0 {
		return 0, false
	}

	var deltaBytes uint64
	for luid, total := range nt.currBytes {
		if prev, ok := nt.prevBytes[luid]; ok && total >= prev {
			deltaBytes += total - prev
		}
	}

	nt.prevBytes, nt.currBytes = nt.currBytes, nt.prevBytes
	nt.lastTime = now

	rateKBps := float64(deltaBytes) / elapsed / 1024.0
	return rateKBps, true
}

func requestNetworkTrackerReset() {
	netLock.Lock()
	netResetRequested = true
	lastNetworkActivity = time.Now()
	networkActiveNow = false
	netLock.Unlock()
}

func getNetworkSnapshot() (rateKBps float64, active bool, lastActive time.Time) {
	netLock.Lock()
	defer netLock.Unlock()
	return currentNetRateKBps, networkActiveNow, lastNetworkActivity
}

// Must only be called from a single OS-locked goroutine (startIdleMonitor).
func setExecutionStateFlags(systemReq, displayReq bool) {
	flags := uintptr(ES_CONTINUOUS)
	if systemReq {
		flags |= ES_SYSTEM_REQUIRED
	}
	if displayReq {
		flags |= ES_DISPLAY_REQUIRED
	}
	setThreadExecutionState.Call(flags)
}

// --- GPU 3D & Video Decode Monitoring (Pure Go pdh.dll + shell32.dll) ---

type gpuTracker struct {
	query     syscall.Handle
	counter   syscall.Handle
	buf       []uint64 // 8-byte aligned buffer for PDH_FMT_COUNTERVALUE_ITEM_W array
	hasSample bool
	opened    bool
}

func newGPUTracker() *gpuTracker {
	return &gpuTracker{}
}

func (gt *gpuTracker) Open() error {
	if gt.opened {
		return nil
	}
	var q syscall.Handle
	ret, _, _ := pdhOpenQuery.Call(0, 0, uintptr(unsafe.Pointer(&q)))
	if ret != 0 {
		return fmt.Errorf("PdhOpenQueryW failed: 0x%x", ret)
	}
	path, err := syscall.UTF16PtrFromString(`\GPU Engine(*)\Utilization Percentage`)
	if err != nil {
		pdhCloseQuery.Call(uintptr(q))
		return err
	}
	var c syscall.Handle
	ret, _, _ = pdhAddEnglishCounter.Call(uintptr(q), uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&c)))
	if ret != 0 {
		pdhCloseQuery.Call(uintptr(q))
		return fmt.Errorf("PdhAddEnglishCounterW failed: 0x%x", ret)
	}
	gt.query = q
	gt.counter = c
	gt.opened = true
	gt.hasSample = false
	return nil
}

func (gt *gpuTracker) Close() {
	if gt.opened && gt.query != 0 {
		pdhCloseQuery.Call(uintptr(gt.query))
	}
	gt.query = 0
	gt.counter = 0
	gt.opened = false
	gt.hasSample = false
}

func (gt *gpuTracker) Reset() {
	gt.Close()
}

func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	s := unsafe.Slice(p, 512)
	n := 0
	for n < len(s) && s[n] != 0 {
		n++
	}
	return syscall.UTF16ToString(s[:n])
}

func classifyGPUEngine(instanceName string) (is3D bool, isVideoDecode bool) {
	lower := strings.ToLower(instanceName)
	if strings.Contains(lower, "engtype_3d") {
		return true, false
	}
	if strings.Contains(lower, "engtype_videodecode") || strings.Contains(lower, "engtype_videocodec") {
		return false, true
	}
	return false, false
}

// Sample returns combined GPU 3D and Video Decode utilization percentages (0..100).
// First call establishes PDH baseline and returns ok=false.
func (gt *gpuTracker) Sample() (pct3D float64, pctVidDec float64, ok bool) {
	if !gt.opened {
		if err := gt.Open(); err != nil {
			return 0, 0, false
		}
	}
	ret, _, _ := pdhCollectQueryData.Call(uintptr(gt.query))
	if ret != 0 {
		gt.Close()
		return 0, 0, false
	}
	if !gt.hasSample {
		gt.hasSample = true
		return 0, 0, false
	}

	var bufSize uint32
	var itemCount uint32
	for attempt := 0; attempt < 3; attempt++ {
		var bufPtr uintptr
		if bufSize > 0 {
			needed := int((bufSize + 7) / 8)
			if len(gt.buf) < needed {
				gt.buf = make([]uint64, needed+512)
			}
			bufSize = uint32(len(gt.buf) * 8)
			bufPtr = uintptr(unsafe.Pointer(&gt.buf[0]))
		}
		ret, _, _ = pdhGetFormattedCounterArray.Call(
			uintptr(gt.counter),
			PDH_FMT_DOUBLE,
			uintptr(unsafe.Pointer(&bufSize)),
			uintptr(unsafe.Pointer(&itemCount)),
			bufPtr,
		)
		if ret == 0 {
			break
		}
		if uint32(ret) == PDH_MORE_DATA && bufSize > 0 {
			continue
		}
		return 0, 0, false
	}
	if ret != 0 {
		return 0, 0, false
	}

	if itemCount == 0 || len(gt.buf) == 0 {
		return 0, 0, true
	}

	items := unsafe.Slice((*PDH_FMT_COUNTERVALUE_ITEM_W)(unsafe.Pointer(&gt.buf[0])), itemCount)
	for i := range items {
		it := &items[i]
		if it.FmtValue.CStatus != PDH_CSTATUS_VALID_DATA && it.FmtValue.CStatus != PDH_CSTATUS_NEW_DATA {
			continue
		}
		val := it.FmtValue.DoubleValue
		if val <= 0 || math.IsNaN(val) || math.IsInf(val, 0) {
			continue
		}
		is3D, isVid := classifyGPUEngine(utf16PtrToString(it.SzName))
		if is3D {
			pct3D += val
		} else if isVid {
			pctVidDec += val
		}
	}

	if pct3D > 100 {
		pct3D = 100
	}
	if pctVidDec > 100 {
		pctVidDec = 100
	}
	return pct3D, pctVidDec, true
}

func isFullscreenD3DActive() bool {
	if err := shQueryUserNotificationState.Find(); err != nil {
		return false
	}
	var state int32
	ret, _, _ := shQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&state)))
	if ret != 0 {
		return false
	}
	return state == QUNS_RUNNING_D3D_FULL_SCREEN
}

func requestGPUTrackerReset() {
	gpuLock.Lock()
	gpuResetRequested = true
	lastGPUActivity = time.Time{}
	lastGPUSampleTime = time.Time{}
	gpuActiveNow = false
	gpuLock.Unlock()
}

func getGPUSnapshot() (pct3D float64, pctVidDec float64, active bool, lastActive time.Time) {
	gpuLock.Lock()
	defer gpuLock.Unlock()
	return currentGPU3DPct, currentGPUVidPct, gpuActiveNow, lastGPUActivity
}

// waitForGPUIdle delays lid-close display off / hibernation while GPU 3D, Video Decode,
// or exclusive fullscreen D3D is active. Returns false if ctx was cancelled (e.g. lid reopened).
func waitForGPUIdle(ctx context.Context, actionName string) bool {
	configLock.RLock()
	preventGPUInit := cfg.PreventSleepOnGPU
	thresholdInit := cfg.GPUThresholdPct
	configLock.RUnlock()

	if !preventGPUInit {
		return ctx.Err() == nil
	}

	gpuLock.Lock()
	lidWaitingForGPUCount++
	staleSample := lastGPUSampleTime.IsZero() || time.Since(lastGPUSampleTime) > 15*time.Second
	gpuLock.Unlock()
	wakeIdleMonitor()

	defer func() {
		gpuLock.Lock()
		if lidWaitingForGPUCount > 0 {
			lidWaitingForGPUCount--
		}
		gpuLock.Unlock()
		wakeIdleMonitor()
	}()

	// If GPU sampling was dormant while user was active, take a fresh 2s reading first.
	if staleSample {
		lidGPU := newGPUTracker()
		defer lidGPU.Close()
		lidGPU.Sample()
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return false
		}
		d3dFull := isFullscreenD3DActive()
		fresh3D, freshVid, ok := lidGPU.Sample()
		if ok || d3dFull {
			now := time.Now()
			above := d3dFull || (thresholdInit > 0 && (fresh3D >= float64(thresholdInit) || freshVid >= float64(thresholdInit)))
			gpuLock.Lock()
			if ok {
				currentGPU3DPct = fresh3D
				currentGPUVidPct = freshVid
			}
			lastGPUSampleTime = now
			if above {
				lastGPUActivity = now
				gpuActiveNow = true
			}
			gpuLock.Unlock()
		}
	}

	waitedForGPU := false
	for {
		configLock.RLock()
		preventGPU := cfg.PreventSleepOnGPU
		threshold := cfg.GPUThresholdPct
		configLock.RUnlock()

		if !preventGPU {
			return ctx.Err() == nil
		}

		pct3D, pctVid, active, lastAct := getGPUSnapshot()
		if !active && (lastAct.IsZero() || time.Since(lastAct) >= 30*time.Second) {
			if waitedForGPU {
				logMsg("GPU idle after lid close (3D: %.1f%%, VideoDecode: %.1f%%). Proceeding with %s.", pct3D, pctVid, actionName)
			}
			return ctx.Err() == nil
		}

		if !waitedForGPU {
			waitedForGPU = true
			logMsg("Lid %s delayed due to GPU activity (3D: %.1f%%, VideoDecode: %.1f%%, threshold: %d%%). Waiting for GPU to become idle...",
				actionName, pct3D, pctVid, threshold)
		}

		select {
		case <-time.After(5 * time.Second):
		case <-ctx.Done():
			return false
		}
	}
}

// --- Device Discovery Helpers ---
func fetchAdapters(script string) []string {
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return []string{}
	}
	lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	var res []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			res = append(res, l)
		}
	}
	return res
}

func getWifiOptions() []string {
	script := `Get-PnpDevice -Class Net | Where-Object { $_.Present -eq $true -and ($_.FriendlyName -match 'Wi-Fi|Wireless|WLAN|802\.11') -and ($_.InstanceId -notmatch '^SWD\\') } | ForEach-Object { "$($_.FriendlyName) [$($_.InstanceId)]" }`
	return fetchAdapters(script)
}

func getBtOptions() []string {
	script := `Get-PnpDevice -Class Bluetooth | Where-Object { $_.Present -eq $true -and $_.InstanceId -notmatch '^(BTHENUM|BTHHFENUM|BTH|SWD)\\' } | ForEach-Object { "$($_.FriendlyName) [$($_.InstanceId)]" }`
	return fetchAdapters(script)
}

func extractInstanceID(selection string) string {
	start := strings.LastIndex(selection, "[")
	end := strings.LastIndex(selection, "]")
	if start != -1 && end != -1 && end > start {
		return selection[start+1 : end]
	}
	return selection
}

// --- Pure Go Win32 Fullscreen Black Screensaver ---

func showScreensaver() {
	ssWinLock.Lock()
	if ssActive {
		ssWinLock.Unlock()
		return
	}
	ssActive = true
	ssCloseRequested = false
	ssWinLock.Unlock()

	go runScreensaverWindow()
}

func hideScreensaver() {
	ssWinLock.Lock()
	hwnd := ssHwnd
	if ssActive && hwnd == 0 {
		ssCloseRequested = true
	}
	ssWinLock.Unlock()

	if hwnd != 0 {
		postMessage.Call(uintptr(hwnd), WM_CLOSE, 0, 0)
	}
}

func ssWndProc(hwnd syscall.Handle, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case WM_SETCURSOR:
		setCursor.Call(0)
		return 1

	case WM_KEYDOWN, WM_KEYUP, WM_CHAR, WM_SYSKEYDOWN,
		WM_LBUTTONDOWN, WM_RBUTTONDOWN, WM_MBUTTONDOWN, WM_XBUTTONDOWN,
		WM_MOUSEWHEEL, WM_MOUSEHWHEEL:
		wakeFromScreensaver()
		return 0

	case WM_MOUSEMOVE:
		if time.Since(ssShownTime) < 250*time.Millisecond {
			return 0
		}
		x := int32(int16(lparam & 0xFFFF))
		y := int32(int16((lparam >> 16) & 0xFFFF))
		if !ssHasMousePos {
			ssHasMousePos = true
			ssInitMouseX = x
			ssInitMouseY = y
			return 0
		}
		dx := x - ssInitMouseX
		dy := y - ssInitMouseY
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx > 2 || dy > 2 {
			wakeFromScreensaver()
		}
		return 0

	case WM_CLOSE:
		destroyWindow.Call(uintptr(hwnd))
		return 0

	case WM_DESTROY:
		postQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := defWindowProc.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
	return ret
}

func runScreensaverWindow() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInstance, _, _ := getModuleHandle.Call(0)
	className, _ := syscall.UTF16PtrFromString("SleepHelperScreensaverClass")

	ssClassOnce.Do(func() {
		blackBrush, _, _ := getStockObject.Call(BLACK_BRUSH)
		wc := WNDCLASSEX{
			Size:       uint32(unsafe.Sizeof(WNDCLASSEX{})),
			WndProc:    syscall.NewCallback(ssWndProc),
			Instance:   syscall.Handle(hInstance),
			Background: syscall.Handle(blackBrush),
			ClassName:  className,
		}
		registerClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	})

	vx, _, _ := getSystemMetrics.Call(SM_XVIRTUALSCREEN)
	vy, _, _ := getSystemMetrics.Call(SM_YVIRTUALSCREEN)
	vw, _, _ := getSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	vh, _, _ := getSystemMetrics.Call(SM_CYVIRTUALSCREEN)
	if vw == 0 || vh == 0 {
		vx, vy = 0, 0
		vw, _, _ = getSystemMetrics.Call(SM_CXSCREEN)
		vh, _, _ = getSystemMetrics.Call(SM_CYSCREEN)
	}

	ssShownTime = time.Now()
	ssHasMousePos = false

	hwnd, _, _ := createWindowEx.Call(
		WS_EX_TOPMOST|WS_EX_TOOLWINDOW,
		uintptr(unsafe.Pointer(className)),
		0,
		WS_POPUP|WS_VISIBLE,
		vx, vy, vw, vh,
		0, 0, hInstance, 0,
	)

	if hwnd == 0 {
		ssWinLock.Lock()
		ssActive = false
		ssCloseRequested = false
		ssWinLock.Unlock()
		logMsg("Error: Failed to create screensaver window.")
		return
	}

	ssWinLock.Lock()
	ssHwnd = syscall.Handle(hwnd)
	shouldClose := ssCloseRequested
	ssWinLock.Unlock()

	if shouldClose {
		destroyWindow.Call(hwnd)
	} else {
		showWindow.Call(hwnd, SW_SHOW)
		setForegroundWindow.Call(hwnd)
		setCursor.Call(0)
	}

	var m MSG
	for {
		ret, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if ret == 0 || ret == ^uintptr(0) {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}

	ssWinLock.Lock()
	ssHwnd = 0
	ssActive = false
	ssCloseRequested = false
	ssWinLock.Unlock()
}

var (
	lastDisplayPulseLock sync.Mutex
	lastDisplayPulseTime time.Time
)

func pulseDisplayAwake() {
	now := time.Now()
	lastDisplayPulseLock.Lock()
	if now.Sub(lastDisplayPulseTime) < 10*time.Second {
		lastDisplayPulseLock.Unlock()
		return
	}
	lastDisplayPulseTime = now
	lastDisplayPulseLock.Unlock()

	// One-shot reset of Windows' display idle timer (no ES_CONTINUOUS, so normal sleep still works when idle).
	setThreadExecutionState.Call(uintptr(ES_DISPLAY_REQUIRED))
}

func recordUserActivity(source string) {
	now := time.Now()
	idleLock.Lock()
	if now.Before(ignoreInputUntil) {
		idleLock.Unlock()
		return
	}
	lastRealInput = now
	idleScreensaverDeferredLogged = false
	idleDisplayDeferredLogged = false
	idleHibernateDeferredLogged = false
	wasTriggered := idleScreensaverTriggered || idleDisplayTriggered || idleHibernateTriggered
	if wasTriggered {
		idleScreensaverTriggered = false
		idleDisplayTriggered = false
		idleHibernateTriggered = false
		logMsg("User activity detected (%s). Resetting idle timers.", source)
	}
	idleLock.Unlock()

	// Only pulse ES_DISPLAY_REQUIRED if Windows' own input timer didn't already see this input.
	if osIdle, _, ok := getOSIdleDuration(); !ok || osIdle > 5*time.Second {
		pulseDisplayAwake()
	}
	if wasTriggered {
		go hideScreensaver()
		wakeIdleMonitor()
	}
}

func wakeFromScreensaver() {
	recordUserActivity("screensaver")
	hideScreensaver()
}

// --- Action Functions ---
func setIgnoreInput() {
	idleLock.Lock()
	ignoreInputUntil = time.Now().Add(2 * time.Second)
	idleLock.Unlock()
}

func turnOffDisplay() {
	hideScreensaver()
	setIgnoreInput()

	configLock.RLock()
	shouldLock := cfg.LockOnDisplayOff
	configLock.RUnlock()

	if shouldLock {
		lockWorkStation.Call()
		logMsg("Workstation locked.")
	}

	// Use PostMessageW (non-blocking) so HWND_BROADCAST never stalls the idle monitor.
	postMessage.Call(uintptr(HWND_BROADCAST), uintptr(WM_SYSCOMMAND), uintptr(SC_MONITORPOWER), uintptr(MONITOR_OFF))
	logMsg("Display turned off.")
}

func disableRadios() {
	radioStateLock.Lock()
	if !radiosEnabled {
		radioStateLock.Unlock()
		return
	}
	radiosEnabled = false
	radioStateLock.Unlock()

	configLock.RLock()
	wifiID := cfg.WifiDeviceID
	btID := cfg.BtDeviceID
	configLock.RUnlock()

	script := fmt.Sprintf(`
		$ErrorActionPreference = 'Continue';
		Get-PnpDevice | Where-Object { $_.InstanceId -eq '%s' } | Disable-PnpDevice -Confirm:$false;
		Get-PnpDevice | Where-Object { $_.InstanceId -eq '%s' -and $_.FriendlyName -match 'Bluetooth' } | Disable-PnpDevice -Confirm:$false;
	`, wifiID, btID)

	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()
	logMsg("Radios disabled successfully (Wi-Fi & Bluetooth).")
}

func enableRadios() {
	configLock.RLock()
	delay := cfg.EnableDelay
	wifiID := cfg.WifiDeviceID
	btID := cfg.BtDeviceID
	configLock.RUnlock()

	if delay > 0 {
		logMsg("Delaying radio enable for %d seconds...", delay)
		time.Sleep(time.Duration(delay) * time.Second)
	}

	radioStateLock.Lock()
	if radiosEnabled {
		radioStateLock.Unlock()
		return
	}
	radiosEnabled = true
	radioStateLock.Unlock()

	script := fmt.Sprintf(`
		$ErrorActionPreference = 'Continue';
		Get-PnpDevice | Where-Object { $_.InstanceId -eq '%s' } | Enable-PnpDevice -Confirm:$false;
		Get-PnpDevice | Where-Object { $_.InstanceId -eq '%s' -and $_.FriendlyName -match 'Bluetooth' } | Enable-PnpDevice -Confirm:$false;
	`, wifiID, btID)

	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()
	logMsg("Radios enabled successfully (Wi-Fi & Bluetooth).")
}

func hibernate() {
	hideScreensaver()
	setIgnoreInput()
	logMsg("Triggering system hibernation...")
	cmd := exec.Command("shutdown.exe", "/h")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()
}

// --- Windows Sleep States (powercfg /a & powercfg /h) ---

const connectivityInStandbyGUID = "F15576E8-98B7-4186-B944-EAFA664402D9"

type powerSleepStates struct {
	S0NetworkDisconnected bool
	S0NetworkConnected    bool
	Hibernate             bool
	Checked               bool
	Err                   string
}

func parsePowerCfgA(output string) powerSleepStates {
	res := powerSleepStates{Checked: true}
	inAvailable := false
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		low := strings.ToLower(line)
		if strings.Contains(low, "are available on this system") {
			inAvailable = true
			continue
		}
		if strings.Contains(low, "are not available on this system") {
			break
		}
		if !inAvailable || line == "" {
			continue
		}
		if strings.Contains(low, "standby (s0 low power idle) network disconnected") {
			res.S0NetworkDisconnected = true
		} else if strings.Contains(low, "standby (s0 low power idle) network connected") {
			res.S0NetworkConnected = true
		} else if low == "hibernate" {
			res.Hibernate = true
		}
	}
	return res
}

func formatPowerSleepStatesStatus(st powerSleepStates) string {
	if !st.Checked {
		return "Sleep States: Checking powercfg /a..."
	}
	if st.Err != "" {
		return fmt.Sprintf("Sleep States: Error (%s)", st.Err)
	}
	s0Text := "S0 Network Disconnected: Not Available"
	if st.S0NetworkDisconnected {
		s0Text = "S0 Network Disconnected: Active"
	} else if st.S0NetworkConnected {
		s0Text = "S0 Network Disconnected: Off (Connected)"
	}
	hibText := "Hibernate: Disabled"
	if st.Hibernate {
		hibText = "Hibernate: Enabled"
	}
	return fmt.Sprintf("%s  |  %s", s0Text, hibText)
}

func queryPowerSleepStates() powerSleepStates {
	cmd := exec.Command("powercfg", "/a")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return powerSleepStates{Checked: true, Err: err.Error()}
	}
	return parsePowerCfgA(string(out))
}

func runHiddenPowerCfg(args ...string) error {
	cmd := exec.Command("powercfg", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func applyS0DisconnectedAndHibernate() error {
	logMsg("Applying Standby (S0 Low Power Idle) Network Disconnected and enabling Hibernate...")

	// Try direct execution first (succeeds when already running elevated).
	err1 := runHiddenPowerCfg("/setdcvalueindex", "scheme_current", "sub_none", connectivityInStandbyGUID, "0")
	err2 := runHiddenPowerCfg("/setacvalueindex", "scheme_current", "sub_none", connectivityInStandbyGUID, "0")
	err3 := runHiddenPowerCfg("/setactive", "scheme_current")
	err4 := runHiddenPowerCfg("/h", "on")
	if err1 == nil && err2 == nil && err3 == nil && err4 == nil {
		logMsg("Applied S0 Network Disconnected and enabled Hibernate directly.")
		return nil
	}

	// Fall back to an elevated cmd.exe via UAC prompt so powercfg /h on can succeed.
	cmdArgs := fmt.Sprintf(
		`/c powercfg /setdcvalueindex scheme_current sub_none %s 0 & powercfg /setacvalueindex scheme_current sub_none %s 0 & powercfg /setactive scheme_current & powercfg /h on`,
		connectivityInStandbyGUID, connectivityInStandbyGUID,
	)
	psScript := fmt.Sprintf(
		`$p = Start-Process -FilePath 'cmd.exe' -ArgumentList '%s' -Verb RunAs -WindowStyle Hidden -PassThru -Wait; exit $p.ExitCode`,
		cmdArgs,
	)
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", psScript)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		logMsg("Failed to apply S0 Network Disconnected / Hibernate (elevated): %v", err)
		return err
	}
	logMsg("Applied S0 Network Disconnected and enabled Hibernate (elevated).")
	return nil
}

// --- Background Monitors ---
func getOSIdleDuration() (time.Duration, uint32, bool) {
	var lii LASTINPUTINFO
	lii.CbSize = uint32(unsafe.Sizeof(lii))
	ret, _, _ := getLastInputInfo.Call(uintptr(unsafe.Pointer(&lii)))
	if ret == 0 {
		return 0, 0, false
	}
	tick, _, _ := getTickCount.Call()
	idleMs := uint32(tick) - lii.DwTime
	return time.Duration(idleMs) * time.Millisecond, lii.DwTime, true
}

// Adaptive idle, network & GPU monitor: sleeps as long as safely possible between checks
// to minimize CPU wakeups and maximize laptop battery life.
func startIdleMonitor() {
	// Lock OS thread so SetThreadExecutionState always runs on the same Windows thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const (
		rawInputArmAfter  = 15 * time.Second // Arm Raw Input only after user stops moving for 15s (0Hz while active)
		netMonitorAfter   = 30 * time.Second // Start GetIfTable2 sampling only after 30s idle (or when Settings is open)
		netSampleInterval = 10 * time.Second // 10s averaging window cuts kernel MIB calls & log churn
		netQuietSamples   = 2                // Require 2 consecutive quiet samples (20s) before clearing sleep lock
		gpuMonitorAfter   = 30 * time.Second // Start PDH GPU sampling only after 30s idle (or when Settings is open)
		gpuSampleInterval = 10 * time.Second // 10s PDH averaging window matches network monitor
		gpuQuietSamples   = 2                // Require 2 consecutive quiet samples (20s) before clearing GPU lock
		maxActiveSleep    = 30 * time.Second
		maxIdleSleep      = 30 * time.Second
	)

	timer := time.NewTimer(rawInputArmAfter)
	defer timer.Stop()

	lastTickTime := time.Now()
	plannedSleep := rawInputArmAfter
	lastNetSample := time.Time{}
	lastGPUSample := time.Time{}

	var lastObservedInputTick uint32 = 0
	if _, dwTime, ok := getOSIdleDuration(); ok {
		lastObservedInputTick = dwTime
	}

	var lastCursorPos POINT
	hasCursorPos := false
	if ret, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&lastCursorPos))); ret != 0 {
		hasCursorPos = true
	}

	tracker := newNetworkTracker()
	gpuMon := newGPUTracker()
	defer gpuMon.Close()

	osSystemPrevented := false
	osDisplayPrevented := false
	netActive := false
	netActiveLogged := false
	quietCount := 0
	rateKBps := 0.0

	gpuActive := false
	gpuActiveLogged := false
	gpuQuietCount := 0
	gpu3DPct := 0.0
	gpuVidPct := 0.0

	updateRawInputArm := func(wantArmed bool) {
		setRawInputArmed(wantArmed)
	}

	for {
		select {
		case <-timer.C:
		case <-monitorWakeCh:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}

		now := time.Now()

		// TIME JUMP DETECTION (woke from sleep/hibernate):
		if now.Sub(lastTickTime) > plannedSleep+15*time.Second {
			logMsg("Time jump detected (woke from sleep/hibernate). Resetting idle timers to prevent race condition.")
			idleLock.Lock()
			lastWakeTime = now
			lastRealInput = now
			idleScreensaverTriggered = false
			idleDisplayTriggered = false
			idleHibernateTriggered = false
			idleScreensaverDeferredLogged = false
			idleDisplayDeferredLogged = false
			idleHibernateDeferredLogged = false
			idleLock.Unlock()

			tracker.Reset()
			lastNetSample = time.Time{}
			netActive = false
			netActiveLogged = false
			quietCount = 0
			rateKBps = 0
			netLock.Lock()
			lastNetworkActivity = now
			lastNetSampleTime = time.Time{}
			currentNetRateKBps = 0
			networkActiveNow = false
			netResetRequested = false
			netLock.Unlock()

			gpuMon.Reset()
			lastGPUSample = time.Time{}
			gpuActive = false
			gpuActiveLogged = false
			gpuQuietCount = 0
			gpu3DPct = 0
			gpuVidPct = 0
			gpuLock.Lock()
			lastGPUActivity = time.Time{}
			lastGPUSampleTime = time.Time{}
			currentGPU3DPct = 0
			currentGPUVidPct = 0
			gpuActiveNow = false
			gpuResetRequested = false
			gpuLock.Unlock()

			if osSystemPrevented || osDisplayPrevented {
				setExecutionStateFlags(false, false)
				osSystemPrevented = false
				osDisplayPrevented = false
			}
			updateRawInputArm(false)

			if _, dwTime, ok := getOSIdleDuration(); ok {
				lastObservedInputTick = dwTime
			}
			if ret, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&lastCursorPos))); ret != 0 {
				hasCursorPos = true
			}

			lastTickTime = now
			plannedSleep = rawInputArmAfter
			timer.Reset(plannedSleep)
			go hideScreensaver()
			go enableRadios()
			continue
		}
		lastTickTime = now

		// Check if resume event requested a network/GPU baseline reset
		netLock.Lock()
		resetReq := netResetRequested
		netResetRequested = false
		lidWaitNet := lidWaitingForNet
		netLock.Unlock()
		if resetReq {
			tracker.Reset()
			lastNetSample = time.Time{}
			quietCount = 0
		}

		gpuLock.Lock()
		gpuResetReq := gpuResetRequested
		gpuResetRequested = false
		lidWaitGPU := lidWaitingForGPUCount > 0
		gpuLock.Unlock()
		if gpuResetReq {
			gpuMon.Reset()
			lastGPUSample = time.Time{}
			gpuQuietCount = 0
		}

		// Read power state & config
		var sps SYSTEM_POWER_STATUS
		getSystemPowerStatus.Call(uintptr(unsafe.Pointer(&sps)))
		isPluggedIn := sps.ACLineStatus == 1

		configLock.RLock()
		sDelay := cfg.IdleScreensaverDelay
		dDelay := cfg.IdleDisplayDelay
		hDelay := cfg.IdleHibernateDelay
		if isPluggedIn {
			sDelay = cfg.IdlePluggedScreensaverDelay
			dDelay = cfg.IdlePluggedDisplayDelay
			hDelay = cfg.IdlePluggedHibernateDelay
		}
		preventNet := cfg.PreventSleepOnNetwork
		netThreshold := cfg.NetworkThresholdKBps
		preventGPU := cfg.PreventSleepOnGPU
		gpuThreshold := cfg.GPUThresholdPct
		configLock.RUnlock()

		idleLock.Lock()
		ignore := now.Before(ignoreInputUntil)
		idleLock.Unlock()

		// --- Multi-source Mouse/Keyboard Activity Check ---
		// 1. Cursor position movement check
		var curPt POINT
		if ret, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&curPt))); ret != 0 {
			if hasCursorPos && (curPt.X != lastCursorPos.X || curPt.Y != lastCursorPos.Y) {
				lastCursorPos = curPt
				if !ignore {
					recordUserActivity("cursor")
				}
			} else {
				lastCursorPos = curPt
				hasCursorPos = true
			}
		}

		// 2. Windows GetLastInputInfo check
		osIdle, dwTime, liiOK := getOSIdleDuration()
		if liiOK && !ignore {
			if dwTime != lastObservedInputTick {
				lastObservedInputTick = dwTime
				recordUserActivity("input")
			} else if osIdle < 5*time.Second {
				recordUserActivity("input")
			}
		}

		// Compute effective idle duration across Raw Input, Cursor, and GetLastInputInfo
		idleLock.Lock()
		ssTriggered := idleScreensaverTriggered
		dispTriggered := idleDisplayTriggered
		hibTriggered := idleHibernateTriggered
		ssDeferredLogged := idleScreensaverDeferredLogged
		dispDeferredLogged := idleDisplayDeferredLogged
		deferredLogged := idleHibernateDeferredLogged
		timeSinceWake := time.Since(lastWakeTime)
		actualIdle := time.Since(lastRealInput)
		idleLock.Unlock()

		if liiOK && !ignore && osIdle < actualIdle {
			actualIdle = osIdle
		}
		actualIdleMins := actualIdle.Minutes()

		// Arm Raw Input ONLY once the user has been idle >= 15s (or a sleep stage is active).
		// While actively moving mouse/keyboard, Raw Input stays disarmed (0 Hz wakeups).
		anyIdleTimer := sDelay > 0 || dDelay > 0 || hDelay > 0
		wantRawInput := anyIdleTimer && (actualIdle >= rawInputArmAfter || ssTriggered || dispTriggered)
		updateRawInputArm(wantRawInput)

		// --- On-Demand Network Usage Sampling ---
		settingsOpen := isSettingsWindowOpen()
		needNetMonitoring := settingsOpen || lidWaitNet || netActive ||
			(preventNet && netThreshold > 0 && actualIdle >= netMonitorAfter)

		samplePeriod := netSampleInterval
		if settingsOpen {
			samplePeriod = 2 * time.Second
		} else if lidWaitNet {
			samplePeriod = 5 * time.Second
		}

		if needNetMonitoring {
			if lastNetSample.IsZero() || now.Sub(lastNetSample) >= samplePeriod {
				lastNetSample = now
				sampledRate, sampleOK := tracker.Sample()
				if sampleOK {
					rateKBps = sampledRate
					above := preventNet && netThreshold > 0 && rateKBps >= float64(netThreshold)
					if above {
						netActive = true
						quietCount = 0
					} else if netActive {
						quietCount++
						// Hysteresis: require consecutive quiet samples before clearing sleep prevention
						if quietCount >= netQuietSamples || !preventNet || netThreshold <= 0 {
							netActive = false
						}
					} else {
						netActive = false
					}

					netLock.Lock()
					currentNetRateKBps = rateKBps
					lastNetSampleTime = now
					if above {
						lastNetworkActivity = now
					}
					networkActiveNow = netActive
					netLock.Unlock()

					if preventNet && netThreshold > 0 {
						if netActive && !netActiveLogged {
							netActiveLogged = true
							logMsg("Network activity detected (%.1f KB/s >= %d KB/s). Keeping system awake.", rateKBps, netThreshold)
						} else if !netActive && netActiveLogged {
							netActiveLogged = false
							logMsg("Network activity dropped below threshold (%.1f KB/s < %d KB/s). Network sleep prevention cleared.", rateKBps, netThreshold)
						}
					} else if netActiveLogged {
						netActiveLogged = false
						logMsg("Network sleep prevention disabled. Sleep prevention cleared.")
					}
				}
			}
		} else {
			// User is actively using the PC and Settings is closed: keep network tracker dormant
			if !lastNetSample.IsZero() {
				tracker.Reset()
				lastNetSample = time.Time{}
				quietCount = 0
				netActive = false
				netActiveLogged = false
			}
		}

		// --- On-Demand GPU 3D / Video Decode & Fullscreen D3D Sampling ---
		needGPUMonitoring := settingsOpen || lidWaitGPU || gpuActive ||
			(preventGPU && actualIdle >= gpuMonitorAfter)

		gpuPeriod := gpuSampleInterval
		if settingsOpen {
			gpuPeriod = 2 * time.Second
		} else if lidWaitGPU {
			gpuPeriod = 5 * time.Second
		}

		if needGPUMonitoring {
			if lastGPUSample.IsZero() || now.Sub(lastGPUSample) >= gpuPeriod {
				lastGPUSample = now
				d3dFull := isFullscreenD3DActive()
				sampled3D, sampledVid, sampleOK := gpuMon.Sample()
				if sampleOK || d3dFull {
					if sampleOK {
						gpu3DPct = sampled3D
						gpuVidPct = sampledVid
					}
					above := preventGPU && (d3dFull || (gpuThreshold > 0 && (gpu3DPct >= float64(gpuThreshold) || gpuVidPct >= float64(gpuThreshold))))
					if above {
						gpuActive = true
						gpuQuietCount = 0
					} else if gpuActive {
						gpuQuietCount++
						// Hysteresis: require consecutive quiet samples before clearing GPU lock
						if gpuQuietCount >= gpuQuietSamples || !preventGPU {
							gpuActive = false
						}
					} else {
						gpuActive = false
					}

					gpuLock.Lock()
					currentGPU3DPct = gpu3DPct
					currentGPUVidPct = gpuVidPct
					lastGPUSampleTime = now
					if above {
						lastGPUActivity = now
					}
					gpuActiveNow = gpuActive
					gpuLock.Unlock()

					if preventGPU {
						if gpuActive && !gpuActiveLogged {
							gpuActiveLogged = true
							logMsg("GPU activity detected (3D: %.1f%%, VideoDecode: %.1f%%, FullscreenD3D: %v, threshold: %d%%). Keeping display & system awake.",
								gpu3DPct, gpuVidPct, d3dFull, gpuThreshold)
						} else if !gpuActive && gpuActiveLogged {
							gpuActiveLogged = false
							logMsg("GPU activity dropped below threshold (3D: %.1f%%, VideoDecode: %.1f%%). Display/sleep prevention cleared.",
								gpu3DPct, gpuVidPct)
						}
					} else if gpuActiveLogged {
						gpuActiveLogged = false
						logMsg("GPU sleep prevention disabled. Display/sleep prevention cleared.")
					}
				}
			}
		} else {
			// User is actively using the PC and Settings is closed: keep PDH query closed
			if !lastGPUSample.IsZero() {
				gpuMon.Reset()
				lastGPUSample = time.Time{}
				gpuQuietCount = 0
				gpuActive = false
				gpuActiveLogged = false
			}
		}

		// --- Unified OS Sleep / Display Prevention (Network + GPU) ---
		wantSystemReq := (preventNet && netThreshold > 0 && netActive) || (preventGPU && gpuActive)
		wantDisplayReq := preventGPU && gpuActive
		if wantSystemReq != osSystemPrevented || wantDisplayReq != osDisplayPrevented {
			setExecutionStateFlags(wantSystemReq, wantDisplayReq)
			osSystemPrevented = wantSystemReq
			osDisplayPrevented = wantDisplayReq
		}

		// --- Idle Stage Evaluation ---
		netLock.Lock()
		lastNetAct := lastNetworkActivity
		netLock.Unlock()
		gpuLock.Lock()
		lastGPUAct := lastGPUActivity
		gpuLock.Unlock()

		gpuBlockedFor := func(delayMins int) bool {
			if !preventGPU {
				return false
			}
			if gpuActive {
				return true
			}
			return !lastGPUAct.IsZero() && time.Since(lastGPUAct).Minutes() < float64(delayMins)
		}

		if anyIdleTimer {
			// 1. Screensaver Check (deferred during GPU 3D / Video Decode activity, e.g. games or streaming)
			if sDelay > 0 && !ssTriggered {
				if actualIdleMins >= float64(sDelay) && timeSinceWake.Minutes() >= float64(sDelay) {
					if gpuBlockedFor(sDelay) {
						if !ssDeferredLogged {
							idleLock.Lock()
							idleScreensaverDeferredLogged = true
							idleLock.Unlock()
							logMsg("Idle screensaver deferred due to GPU activity (3D: %.1f%%, VideoDecode: %.1f%%, threshold: %d%%, last active: %s ago).",
								gpu3DPct, gpuVidPct, gpuThreshold, time.Since(lastGPUAct).Round(time.Second))
						}
					} else {
						idleLock.Lock()
						idleScreensaverTriggered = true
						idleScreensaverDeferredLogged = false
						idleLock.Unlock()
						ssTriggered = true

						logMsg("Machine idle for %d minutes. Activating custom black screensaver...", sDelay)
						showScreensaver()
					}
				}
			}

			// 2. Display Off Check (deferred during GPU 3D / Video Decode activity)
			if dDelay > 0 && !dispTriggered {
				if actualIdleMins >= float64(dDelay) && timeSinceWake.Minutes() >= float64(dDelay) {
					if gpuBlockedFor(dDelay) {
						if !dispDeferredLogged {
							idleLock.Lock()
							idleDisplayDeferredLogged = true
							idleLock.Unlock()
							logMsg("Idle display off deferred due to GPU activity (3D: %.1f%%, VideoDecode: %.1f%%, threshold: %d%%, last active: %s ago).",
								gpu3DPct, gpuVidPct, gpuThreshold, time.Since(lastGPUAct).Round(time.Second))
						}
					} else {
						idleLock.Lock()
						idleDisplayTriggered = true
						idleDisplayDeferredLogged = false
						idleLock.Unlock()
						dispTriggered = true

						logMsg("Machine idle for %d minutes. Turning off display...", dDelay)
						turnOffDisplay()
					}
				}
			}

			// 3. Hibernate Check (deferred while GPU or network is active or recently active)
			if hDelay > 0 && !hibTriggered {
				if actualIdleMins >= float64(hDelay) && timeSinceWake.Minutes() >= float64(hDelay) {
					netIdleMins := time.Since(lastNetAct).Minutes()
					netBlocking := preventNet && netThreshold > 0 && (netActive || netIdleMins < float64(hDelay))
					gpuBlocking := gpuBlockedFor(hDelay)
					if netBlocking || gpuBlocking {
						if !deferredLogged {
							idleLock.Lock()
							idleHibernateDeferredLogged = true
							idleLock.Unlock()
							if gpuBlocking {
								logMsg("Idle hibernate deferred due to GPU activity (3D: %.1f%%, VideoDecode: %.1f%%, threshold: %d%%, last active: %s ago).",
									gpu3DPct, gpuVidPct, gpuThreshold, time.Since(lastGPUAct).Round(time.Second))
							} else {
								logMsg("Idle hibernate deferred due to network activity (current: %.1f KB/s, threshold: %d KB/s, last active: %s ago).",
									rateKBps, netThreshold, time.Since(lastNetAct).Round(time.Second))
							}
						}
					} else {
						idleLock.Lock()
						idleHibernateTriggered = true
						idleHibernateDeferredLogged = false
						idleLock.Unlock()
						hibTriggered = true

						logMsg("Machine idle for %d minutes. Triggering idle sleep sequence...", hDelay)
						go func() {
							disableRadios()
							hibernate()
						}()
					}
				}
			}
		}

		// --- Compute Optimal Adaptive Sleep Duration ---
		nextSleep := 60 * time.Second
		if settingsOpen {
			nextSleep = 2 * time.Second
		} else if lidWaitNet || lidWaitGPU {
			nextSleep = 5 * time.Second
		} else {
			if anyIdleTimer {
				nextSleep = maxIdleSleep

				// Wake in time to arm Raw Input if approaching 15s idle
				if !rawInputArmedState.Load() && actualIdle < rawInputArmAfter {
					rem := rawInputArmAfter - actualIdle
					if rem < nextSleep {
						nextSleep = rem
					}
				}

				// Wake in time for the earliest untriggered idle stage
				considerDelay := func(delayMins int, triggered bool) {
					if delayMins <= 0 || triggered {
						return
					}
					target := time.Duration(delayMins) * time.Minute
					rem := target - actualIdle
					if remWake := target - timeSinceWake; remWake > rem {
						rem = remWake
					}
					if preventGPU && !lastGPUAct.IsZero() {
						if remGPU := target - time.Since(lastGPUAct); remGPU > rem {
							rem = remGPU
						}
					}
					if rem < time.Second {
						rem = time.Second
					}
					if rem < nextSleep {
						nextSleep = rem
					}
				}
				considerDelay(sDelay, ssTriggered)
				considerDelay(dDelay, dispTriggered)
				considerDelay(hDelay, hibTriggered)
			}

			if preventNet && netThreshold > 0 {
				if actualIdle < netMonitorAfter && !netActive {
					rem := netMonitorAfter - actualIdle
					if rem > maxActiveSleep {
						rem = maxActiveSleep
					}
					if rem < nextSleep {
						nextSleep = rem
					}
				} else {
					if netSampleInterval < nextSleep {
						nextSleep = netSampleInterval
					}
				}
			}

			if preventGPU {
				if actualIdle < gpuMonitorAfter && !gpuActive {
					rem := gpuMonitorAfter - actualIdle
					if rem > maxActiveSleep {
						rem = maxActiveSleep
					}
					if rem < nextSleep {
						nextSleep = rem
					}
				} else {
					if gpuSampleInterval < nextSleep {
						nextSleep = gpuSampleInterval
					}
				}
			}
		}

		if nextSleep < time.Second {
			nextSleep = time.Second
		}

		plannedSleep = nextSleep
		timer.Reset(plannedSleep)
	}
}

func applyRawInputRegistration(hwnd syscall.Handle, arm bool) {
	var rawDevices [2]RAWINPUTDEVICE
	if arm {
		rawDevices = [2]RAWINPUTDEVICE{
			{
				UsUsagePage: HID_USAGE_PAGE_GENERIC,
				UsUsage:     HID_USAGE_GENERIC_MOUSE,
				DwFlags:     RIDEV_INPUTSINK,
				HwndTarget:  hwnd,
			},
			{
				UsUsagePage: HID_USAGE_PAGE_GENERIC,
				UsUsage:     HID_USAGE_GENERIC_KEYBOARD,
				DwFlags:     RIDEV_INPUTSINK,
				HwndTarget:  hwnd,
			},
		}
	} else {
		rawDevices = [2]RAWINPUTDEVICE{
			{
				UsUsagePage: HID_USAGE_PAGE_GENERIC,
				UsUsage:     HID_USAGE_GENERIC_MOUSE,
				DwFlags:     RIDEV_REMOVE,
				HwndTarget:  0,
			},
			{
				UsUsagePage: HID_USAGE_PAGE_GENERIC,
				UsUsage:     HID_USAGE_GENERIC_KEYBOARD,
				DwFlags:     RIDEV_REMOVE,
				HwndTarget:  0,
			},
		}
	}
	if ret, _, _ := registerRawInputDevices.Call(
		uintptr(unsafe.Pointer(&rawDevices[0])),
		uintptr(len(rawDevices)),
		unsafe.Sizeof(rawDevices[0]),
	); ret != 0 {
		rawInputArmedState.Store(arm)
	}
}

func handleRawInput(hwnd syscall.Handle, lparam uintptr) {
	var raw RAWINPUT_MOUSE
	size := uint32(unsafe.Sizeof(raw))
	ret, _, _ := getRawInputData.Call(
		lparam,
		RID_INPUT,
		uintptr(unsafe.Pointer(&raw)),
		uintptr(unsafe.Pointer(&size)),
		unsafe.Sizeof(RAWINPUTHEADER{}),
	)
	if ret == ^uintptr(0) || ret == 0 {
		return
	}
	if raw.Header.HDevice == 0 {
		return
	}

	switch raw.Header.DwType {
	case RIM_TYPEKEYBOARD:
		// Any hardware keyboard event counts as activity.
	case RIM_TYPEMOUSE:
		if raw.Mouse.LLastX == 0 && raw.Mouse.LLastY == 0 && raw.Mouse.UsButtonFlags == 0 && raw.Mouse.UsButtonData == 0 {
			return
		}
	default:
		return
	}

	// Disarm Raw Input immediately on first real activity so active mouse/kb use incurs 0 Hz wakeups.
	applyRawInputRegistration(hwnd, false)
	recordUserActivity("mouse/keyboard")
}

func wndProc(hwnd syscall.Handle, msg uint32, wparam, lparam uintptr) uintptr {
	if msg == WM_APP_SET_RAW_INPUT {
		applyRawInputRegistration(hwnd, wparam != 0)
		return 0
	}

	if msg == WM_INPUT {
		handleRawInput(hwnd, lparam)
		ret, _, _ := defWindowProc.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
		return ret
	}

	if msg == WM_POWERBROADCAST {
		if wparam == PBT_POWERSETTINGCHANGE && lparam != 0 {
			var header struct {
				PowerSetting syscall.GUID
				DataLength   uint32
			}
			rtlMoveMemory.Call(uintptr(unsafe.Pointer(&header)), lparam, unsafe.Sizeof(header))

			if header.PowerSetting == GUID_LIDSWITCH_STATE_CHANGE {
				if header.DataLength == 4 {
					var state int32
					rtlMoveMemory.Call(uintptr(unsafe.Pointer(&state)), lparam+unsafe.Sizeof(header), unsafe.Sizeof(state))

					if lastLidState == -1 {
						lastLidState = state
						stateStr := "OPEN"
						if state == 0 {
							stateStr = "CLOSED"
						}
						logMsg("Initial lid state is %s. Skipping action on first run.", stateStr)
					} else if state != lastLidState {
						lastLidState = state

						if state == 0 {
							// Lid Closed
							logMsg("Hardware Interrupt: Lid CLOSED.")
							go hideScreensaver()

							pendingActionLock.Lock()
							if cancelPendingAction != nil {
								cancelPendingAction()
							}
							pendingActionCtx, cancelPendingAction = context.WithCancel(context.Background())
							ctx := pendingActionCtx
							pendingActionLock.Unlock()

							configLock.RLock()
							lDisp := cfg.LidDisplayDelay
							lHib := cfg.LidHibernateDelay
							configLock.RUnlock()

							if lDisp >= 0 {
								go func(c context.Context) {
									if lDisp > 0 {
										logMsg("Lid display off scheduled in %d minutes...", lDisp)
										select {
										case <-time.After(time.Duration(lDisp) * time.Minute):
										case <-c.Done():
											return
										}
									}
									if !waitForGPUIdle(c, "display off") {
										return
									}
									if c.Err() == nil {
										logMsg("Turning off display due to lid close.")
										turnOffDisplay()
									}
								}(ctx)
							}

							if lHib >= 0 {
								go func(c context.Context) {
									if lHib > 0 {
										logMsg("Lid hibernation scheduled in %d minutes...", lHib)
										select {
										case <-time.After(time.Duration(lHib) * time.Minute):
										case <-c.Done():
											return
										}
									}
									if c.Err() != nil {
										return
									}

									// Optionally wait for active network transfers before hibernating on lid close
									configLock.RLock()
									delayLidNetInit := cfg.DelayLidHibernateOnNetwork
									thresholdInit := cfg.NetworkThresholdKBps
									configLock.RUnlock()

									if delayLidNetInit && thresholdInit > 0 {
										netLock.Lock()
										lidWaitingForNet = true
										staleSample := lastNetSampleTime.IsZero() || time.Since(lastNetSampleTime) > 15*time.Second
										netLock.Unlock()
										wakeIdleMonitor()

										defer func() {
											netLock.Lock()
											lidWaitingForNet = false
											netLock.Unlock()
											wakeIdleMonitor()
										}()

										// If network sampling was dormant while user was active, take a fresh 2s reading first.
										if staleSample {
											lidTracker := newNetworkTracker()
											lidTracker.Sample()
											select {
											case <-time.After(2 * time.Second):
											case <-c.Done():
												return
											}
											if freshRate, ok := lidTracker.Sample(); ok {
												now := time.Now()
												netLock.Lock()
												currentNetRateKBps = freshRate
												lastNetSampleTime = now
												if freshRate >= float64(thresholdInit) {
													lastNetworkActivity = now
													networkActiveNow = true
												}
												netLock.Unlock()
											}
										}

										waitedForNet := false
										for {
											configLock.RLock()
											delayLidNet := cfg.DelayLidHibernateOnNetwork
											threshold := cfg.NetworkThresholdKBps
											configLock.RUnlock()

											if !delayLidNet || threshold <= 0 {
												break
											}

											rate, active, lastAct := getNetworkSnapshot()
											if !active && time.Since(lastAct) >= 30*time.Second {
												if waitedForNet {
													logMsg("Network idle after lid close (%.1f KB/s < %d KB/s). Proceeding with hibernation.", rate, threshold)
												}
												break
											}

											if !waitedForNet {
												waitedForNet = true
												logMsg("Lid hibernate delayed due to active network traffic (%.1f KB/s, threshold: %d KB/s). Waiting for network to become idle...", rate, threshold)
											}

											select {
											case <-time.After(5 * time.Second):
											case <-c.Done():
												return
											}
										}
									}

									if !waitForGPUIdle(c, "hibernation") {
										return
									}

									if c.Err() == nil {
										logMsg("Executing lid sleep sequence (disabling radios & hibernating).")
										disableRadios()
										hibernate()
									}
								}(ctx)
							}

						} else {
							// Lid Opened
							logMsg("Hardware Interrupt: Lid OPEN.")
							pendingActionLock.Lock()
							if cancelPendingAction != nil {
								cancelPendingAction()
								cancelPendingAction = nil
								logMsg("Pending lid close actions cancelled.")
							}
							pendingActionLock.Unlock()

							idleLock.Lock()
							idleScreensaverTriggered = false
							idleDisplayTriggered = false
							idleScreensaverDeferredLogged = false
							idleDisplayDeferredLogged = false
							idleHibernateDeferredLogged = false
							idleLock.Unlock()

							go hideScreensaver()
							go enableRadios()
							wakeIdleMonitor()
						}
					}
				}
			}
		} else if wparam == PBT_APMPOWERSTATUSCHANGE {
			// AC/battery power source changed; re-evaluate battery vs plugged-in timers immediately.
			wakeIdleMonitor()
		} else if wparam == PBT_APMRESUMESUSPEND || wparam == PBT_APMRESUMEAUTOMATIC {
			logMsg("System Event: Resumed from Suspend/Hibernation (Event 0x%04X).", wparam)

			idleLock.Lock()
			lastWakeTime = time.Now()
			lastRealInput = time.Now()
			idleScreensaverTriggered = false
			idleDisplayTriggered = false
			idleHibernateTriggered = false
			idleScreensaverDeferredLogged = false
			idleDisplayDeferredLogged = false
			idleHibernateDeferredLogged = false
			idleLock.Unlock()

			requestNetworkTrackerReset()
			requestGPUTrackerReset()
			wakeIdleMonitor()

			go hideScreensaver()
			go enableRadios()
		}
	}
	ret, _, _ := defWindowProc.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
	return ret
}

func startWin32MessagePump() {
	runtime.LockOSThread()

	hInstance, _, _ := getModuleHandle.Call(0)
	className, _ := syscall.UTF16PtrFromString("SleepHelperClass")

	wndClass := WNDCLASSEX{
		Size:      uint32(unsafe.Sizeof(WNDCLASSEX{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  syscall.Handle(hInstance),
		ClassName: className,
	}

	registerClassEx.Call(uintptr(unsafe.Pointer(&wndClass)))

	hwnd, _, _ := createWindowEx.Call(0, uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, 0, hInstance, 0)
	if hwnd == 0 {
		logMsg("Error: Failed to create hidden message window.")
		return
	}

	msgHwndLock.Lock()
	msgHwnd = syscall.Handle(hwnd)
	msgHwndLock.Unlock()

	registerPowerSettingNotification.Call(hwnd, uintptr(unsafe.Pointer(&GUID_LIDSWITCH_STATE_CHANGE)), DEVICE_NOTIFY_WINDOW_HANDLE)
	// Raw Input starts disarmed (0 Hz overhead while active) and is armed on demand when idle >= 15s.

	var msg MSG
	for {
		ret, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 || ret == ^uintptr(0) {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

// --- Pure Go Tray Icon PNG Generator ---

func makeTrayIconPNG(fg color.RGBA) []byte {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	// Draw an anti-aliased crescent moon + two small stars
	cx, cy := 15.0, 16.0
	outerR := 12.0
	cutX, cutY := 20.5, 13.0
	cutR := 9.8

	stars := [][3]float64{
		{23.5, 9.0, 1.8},
		{25.5, 16.5, 1.3},
	}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			px := float64(x) + 0.5
			py := float64(y) + 0.5

			// Signed distance to outer circle and cutout circle
			dOuter := math.Hypot(px-cx, py-cy) - outerR
			dCut := math.Hypot(px-cutX, py-cutY) - cutR

			// Crescent coverage via smoothstep anti-aliasing
			outerCov := clamp01(0.5 - dOuter)
			cutCov := clamp01(0.5 - dCut)
			alpha := outerCov * (1.0 - cutCov)

			// Add stars
			for _, st := range stars {
				dStar := math.Hypot(px-st[0], py-st[1]) - st[2]
				starCov := clamp01(0.5 - dStar)
				if starCov > alpha {
					alpha = starCov
				}
			}

			if alpha > 0 {
				a := uint8(math.Round(alpha * float64(fg.A)))
				img.SetNRGBA(x, y, color.NRGBA{R: fg.R, G: fg.G, B: fg.B, A: a})
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// --- Pure Go Win32 Settings Window ---

type settingsWindowState struct {
	hwnd             syscall.Handle
	uiFont           syscall.Handle
	titleFont        syscall.Handle
	wifiCombo        syscall.Handle
	btCombo          syscall.Handle
	enDelayEdit      syscall.Handle
	lidDispEdit      syscall.Handle
	lidHibEdit       syscall.Handle
	idleSsEdit       syscall.Handle
	idlePlugSsEdit   syscall.Handle
	idleDispEdit     syscall.Handle
	idlePlugDispEdit syscall.Handle
	idleHibEdit      syscall.Handle
	idlePlugHibEdit  syscall.Handle
	netThreshEdit    syscall.Handle
	gpuThreshEdit    syscall.Handle
	startupCheck     syscall.Handle
	lockCheck        syscall.Handle
	netIdleCheck     syscall.Handle
	netLidCheck      syscall.Handle
	gpuIdleCheck     syscall.Handle
	powerStateLabel  syscall.Handle
	applyPowerBtn    syscall.Handle
	statusLabel      syscall.Handle

	adaptersMu      sync.Mutex
	adaptersLoaded  bool
	fetchedWifiOpts []string
	fetchedBtOpts   []string

	powerStateMu  sync.Mutex
	powerState    powerSleepStates
	powerApplying bool
}

func showSettingsWindow() {
	settingsWinLock.Lock()
	if settingsWinOpen {
		hwnd := settingsHwnd
		settingsWinLock.Unlock()
		if hwnd != 0 {
			showWindow.Call(uintptr(hwnd), SW_RESTORE)
			setForegroundWindow.Call(uintptr(hwnd))
		}
		return
	}
	settingsWinOpen = true
	settingsWinLock.Unlock()

	go runSettingsWindow()
}

func getControlText(hwnd syscall.Handle) string {
	length, _, _ := getWindowTextLength.Call(uintptr(hwnd))
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	getWindowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), length+1)
	return syscall.UTF16ToString(buf)
}

func setControlText(hwnd syscall.Handle, text string) {
	p, _ := syscall.UTF16PtrFromString(text)
	setWindowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(p)))
}

func getComboSelectedText(combo syscall.Handle) string {
	idx, _, _ := sendMessage.Call(uintptr(combo), CB_GETCURSEL, 0, 0)
	if idx == CB_ERR {
		return ""
	}
	length, _, _ := sendMessage.Call(uintptr(combo), CB_GETLBTEXTLEN, idx, 0)
	if length == CB_ERR || length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	sendMessage.Call(uintptr(combo), CB_GETLBTEXT, idx, uintptr(unsafe.Pointer(&buf[0])))
	return syscall.UTF16ToString(buf)
}

func populateCombo(combo syscall.Handle, options []string, savedID string, fallbackPrefix string) {
	sendMessage.Call(uintptr(combo), CB_RESETCONTENT, 0, 0)

	selectedIdx := 0
	found := false
	for i, opt := range options {
		if savedID != "" && strings.Contains(opt, "["+savedID+"]") {
			found = true
			selectedIdx = i
			break
		}
	}
	if !found && savedID != "" {
		options = append(options, fmt.Sprintf("%s [%s]", fallbackPrefix, savedID))
		selectedIdx = len(options) - 1
	}

	for _, opt := range options {
		p, _ := syscall.UTF16PtrFromString(opt)
		sendMessage.Call(uintptr(combo), CB_ADDSTRING, 0, uintptr(unsafe.Pointer(p)))
	}
	if len(options) > 0 {
		sendMessage.Call(uintptr(combo), CB_SETCURSEL, uintptr(selectedIdx), 0)
	}
}

func isChecked(chk syscall.Handle) bool {
	ret, _, _ := sendMessage.Call(uintptr(chk), BM_GETCHECK, 0, 0)
	return ret == BST_CHECKED
}

func setChecked(chk syscall.Handle, checked bool) {
	val := uintptr(BST_UNCHECKED)
	if checked {
		val = BST_CHECKED
	}
	sendMessage.Call(uintptr(chk), BM_SETCHECK, val, 0)
}

func formatSettingsStatusText() string {
	rate, netAct, _ := getNetworkSnapshot()
	gpu3D, gpuVid, gpuAct, _ := getGPUSnapshot()
	configLock.RLock()
	preventNet := cfg.PreventSleepOnNetwork
	netThresh := cfg.NetworkThresholdKBps
	preventGPU := cfg.PreventSleepOnGPU
	configLock.RUnlock()

	netState := "Idle"
	if !preventNet || netThresh <= 0 {
		netState = "Off"
	} else if netAct {
		netState = "Awake"
	}

	gpuState := "Idle"
	if !preventGPU {
		gpuState = "Off"
	} else if gpuAct {
		gpuState = "Awake"
	}

	return fmt.Sprintf("Net: %.1f KB/s (%s)  |  GPU 3D: %.0f%% Vid: %.0f%% (%s)", rate, netState, gpu3D, gpuVid, gpuState)
}

func saveSettingsFromWindow(st *settingsWindowState) {
	configLock.Lock()

	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.enDelayEdit))); err == nil {
		cfg.EnableDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.lidHibEdit))); err == nil {
		cfg.LidHibernateDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.lidDispEdit))); err == nil {
		cfg.LidDisplayDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.idleSsEdit))); err == nil {
		cfg.IdleScreensaverDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.idlePlugSsEdit))); err == nil {
		cfg.IdlePluggedScreensaverDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.idleDispEdit))); err == nil {
		cfg.IdleDisplayDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.idlePlugDispEdit))); err == nil {
		cfg.IdlePluggedDisplayDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.idleHibEdit))); err == nil {
		cfg.IdleHibernateDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.idlePlugHibEdit))); err == nil {
		cfg.IdlePluggedHibernateDelay = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.netThreshEdit))); err == nil && val >= 0 {
		cfg.NetworkThresholdKBps = val
	}
	if val, err := strconv.Atoi(strings.TrimSpace(getControlText(st.gpuThreshEdit))); err == nil && val >= 0 {
		cfg.GPUThresholdPct = val
	}

	st.adaptersMu.Lock()
	loaded := st.adaptersLoaded
	st.adaptersMu.Unlock()
	if loaded {
		if sel := getComboSelectedText(st.wifiCombo); sel != "" {
			cfg.WifiDeviceID = extractInstanceID(sel)
		}
		if sel := getComboSelectedText(st.btCombo); sel != "" {
			cfg.BtDeviceID = extractInstanceID(sel)
		}
	}

	cfg.LockOnDisplayOff = isChecked(st.lockCheck)
	cfg.PreventSleepOnNetwork = isChecked(st.netIdleCheck)
	cfg.DelayLidHibernateOnNetwork = isChecked(st.netLidCheck)
	cfg.PreventSleepOnGPU = isChecked(st.gpuIdleCheck)

	configLock.Unlock()
	saveConfig()
}

func settingsWndProc(hwnd syscall.Handle, msg uint32, wparam, lparam uintptr) uintptr {
	st := settingsState

	switch msg {
	case WM_CTLCOLORSTATIC:
		setBkMode.Call(wparam, TRANSPARENT)
		brush, _, _ := getSysColorBrush.Call(COLOR_BTNFACE)
		return brush

	case WM_APP_ADAPTERS_LOADED:
		if st != nil {
			st.adaptersMu.Lock()
			wifiOpts := st.fetchedWifiOpts
			btOpts := st.fetchedBtOpts
			st.adaptersLoaded = true
			st.adaptersMu.Unlock()

			configLock.RLock()
			wifiID := cfg.WifiDeviceID
			btID := cfg.BtDeviceID
			configLock.RUnlock()

			populateCombo(st.wifiCombo, wifiOpts, wifiID, "Saved Wi-Fi")
			populateCombo(st.btCombo, btOpts, btID, "Saved Bluetooth")
		}
		return 0

	case WM_APP_POWER_STATES_LOADED:
		if st != nil {
			st.powerStateMu.Lock()
			ps := st.powerState
			st.powerApplying = false
			st.powerStateMu.Unlock()

			if st.powerStateLabel != 0 {
				setControlText(st.powerStateLabel, formatPowerSleepStatesStatus(ps))
			}
			if st.applyPowerBtn != 0 {
				enableWindow.Call(uintptr(st.applyPowerBtn), 1)
			}
		}
		return 0

	case WM_TIMER:
		if st != nil && st.statusLabel != 0 {
			setControlText(st.statusLabel, formatSettingsStatusText())
		}
		return 0

	case WM_COMMAND:
		ctrlID := int(wparam & 0xFFFF)
		notifyCode := int((wparam >> 16) & 0xFFFF)

		switch ctrlID {
		case ctrlIDStartup:
			if notifyCode == BN_CLICKED && st != nil {
				setStartup(isChecked(st.startupCheck))
			}
			return 0

		case ctrlIDApplyPower:
			if notifyCode == BN_CLICKED && st != nil {
				st.powerStateMu.Lock()
				if st.powerApplying {
					st.powerStateMu.Unlock()
					return 0
				}
				st.powerApplying = true
				st.powerStateMu.Unlock()

				if st.applyPowerBtn != 0 {
					enableWindow.Call(uintptr(st.applyPowerBtn), 0)
				}
				if st.powerStateLabel != 0 {
					setControlText(st.powerStateLabel, "Sleep States: Applying S0 Network Disconnected & Hibernate...")
				}

				go func(targetHwnd syscall.Handle, state *settingsWindowState) {
					_ = applyS0DisconnectedAndHibernate()
					ps := queryPowerSleepStates()

					state.powerStateMu.Lock()
					state.powerState = ps
					state.powerStateMu.Unlock()

					postMessage.Call(uintptr(targetHwnd), WM_APP_POWER_STATES_LOADED, 0, 0)
				}(hwnd, st)
			}
			return 0

		case ctrlIDOpenLog:
			if notifyCode == BN_CLICKED {
				openLogFile()
			}
			return 0

		case ctrlIDSave, IDOK:
			if st != nil {
				saveSettingsFromWindow(st)
			}
			destroyWindow.Call(uintptr(hwnd))
			return 0

		case IDCANCEL:
			destroyWindow.Call(uintptr(hwnd))
			return 0
		}

	case WM_CLOSE:
		destroyWindow.Call(uintptr(hwnd))
		return 0

	case WM_DESTROY:
		killTimer.Call(uintptr(hwnd), 1)
		if st != nil {
			if st.uiFont != 0 {
				deleteObject.Call(uintptr(st.uiFont))
			}
			if st.titleFont != 0 {
				deleteObject.Call(uintptr(st.titleFont))
			}
		}
		postQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := defWindowProc.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
	return ret
}

func runSettingsWindow() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInstance, _, _ := getModuleHandle.Call(0)
	className, _ := syscall.UTF16PtrFromString("SleepHelperSettingsClass")

	settingsClassOnce.Do(func() {
		arrow, _, _ := loadCursor.Call(0, IDC_ARROW)
		wc := WNDCLASSEX{
			Size:       uint32(unsafe.Sizeof(WNDCLASSEX{})),
			WndProc:    syscall.NewCallback(settingsWndProc),
			Instance:   syscall.Handle(hInstance),
			Cursor:     syscall.Handle(arrow),
			Background: syscall.Handle(COLOR_BTNFACE + 1),
			ClassName:  className,
		}
		registerClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	})

	titlePtr, _ := syscall.UTF16PtrFromString("Sleep Helper - Settings")
	style := uintptr(WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX)

	// Create hidden first to query exact monitor DPI
	hwndRaw, _, _ := createWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(titlePtr)),
		style,
		0, 0, 100, 100,
		0, 0, hInstance, 0,
	)
	if hwndRaw == 0 {
		settingsWinLock.Lock()
		settingsWinOpen = false
		settingsWinLock.Unlock()
		logMsg("Error: Failed to create settings window.")
		return
	}
	hwnd := syscall.Handle(hwndRaw)

	dpi := 96
	if err := getDpiForWindow.Find(); err == nil {
		if d, _, _ := getDpiForWindow.Call(hwndRaw); d >= 96 {
			dpi = int(d)
		}
	}
	sc := func(px int) int32 {
		return int32((px*dpi + 48) / 96)
	}

	// Create DPI-scaled Segoe UI fonts
	fontName, _ := syscall.UTF16PtrFromString("Segoe UI")
	uiFontHeight := -int32((9*dpi + 36) / 72)
	titleFontHeight := -int32((11*dpi + 36) / 72)

	uiFontRaw, _, _ := createFont.Call(
		uintptr(uiFontHeight), 0, 0, 0, FW_NORMAL, 0, 0, 0,
		DEFAULT_CHARSET, OUT_DEFAULT_PRECIS, CLIP_DEFAULT_PRECIS, CLEARTYPE_QUALITY, DEFAULT_PITCH,
		uintptr(unsafe.Pointer(fontName)),
	)
	titleFontRaw, _, _ := createFont.Call(
		uintptr(titleFontHeight), 0, 0, 0, FW_BOLD, 0, 0, 0,
		DEFAULT_CHARSET, OUT_DEFAULT_PRECIS, CLIP_DEFAULT_PRECIS, CLEARTYPE_QUALITY, DEFAULT_PITCH,
		uintptr(unsafe.Pointer(fontName)),
	)

	st := &settingsWindowState{
		hwnd:      hwnd,
		uiFont:    syscall.Handle(uiFontRaw),
		titleFont: syscall.Handle(titleFontRaw),
	}
	settingsState = st

	settingsWinLock.Lock()
	settingsHwnd = hwnd
	settingsWinLock.Unlock()

	// Helper builders for controls
	staticClass, _ := syscall.UTF16PtrFromString("STATIC")
	editClass, _ := syscall.UTF16PtrFromString("EDIT")
	buttonClass, _ := syscall.UTF16PtrFromString("BUTTON")
	comboClass, _ := syscall.UTF16PtrFromString("COMBOBOX")

	createCtrl := func(cls *uint16, text string, exStyle, ctrlStyle uintptr, x, y, w, h int, id uintptr, font syscall.Handle) syscall.Handle {
		tp, _ := syscall.UTF16PtrFromString(text)
		c, _, _ := createWindowEx.Call(
			exStyle,
			uintptr(unsafe.Pointer(cls)),
			uintptr(unsafe.Pointer(tp)),
			WS_CHILD|WS_VISIBLE|ctrlStyle,
			uintptr(sc(x)), uintptr(sc(y)), uintptr(sc(w)), uintptr(sc(h)),
			hwndRaw, id, hInstance, 0,
		)
		if font != 0 {
			sendMessage.Call(c, WM_SETFONT, uintptr(font), 1)
		}
		return syscall.Handle(c)
	}

	const (
		clientW = 590
		marginX = 18
		labelW  = 295
		fieldX  = marginX + labelW + 10
		fieldW  = clientW - fieldX - marginX
		rowH    = 28
	)

	y := 14
	createCtrl(staticClass, "Power, Radio & Network Settings", 0, SS_CENTER|SS_CENTERIMAGE, marginX, y, clientW-2*marginX, 26, 0, st.titleFont)
	y += 34

	configLock.RLock()
	curCfg := cfg
	configLock.RUnlock()

	addComboRow := func(label string, id uintptr, initialText string) syscall.Handle {
		createCtrl(staticClass, label, 0, SS_LEFT|SS_CENTERIMAGE, marginX, y, labelW, 22, 0, st.uiFont)
		cb := createCtrl(comboClass, "", 0, CBS_DROPDOWNLIST|WS_VSCROLL|WS_TABSTOP, fieldX, y, fieldW, 220, id, st.uiFont)
		p, _ := syscall.UTF16PtrFromString(initialText)
		sendMessage.Call(uintptr(cb), CB_ADDSTRING, 0, uintptr(unsafe.Pointer(p)))
		sendMessage.Call(uintptr(cb), CB_SETCURSEL, 0, 0)
		y += rowH + 2
		return cb
	}

	addEditRow := func(label string, val int) syscall.Handle {
		createCtrl(staticClass, label, 0, SS_LEFT|SS_CENTERIMAGE, marginX, y, labelW, 22, 0, st.uiFont)
		ed := createCtrl(editClass, strconv.Itoa(val), WS_EX_CLIENTEDGE, ES_AUTOHSCROLL|WS_TABSTOP, fieldX, y, fieldW, 22, 0, st.uiFont)
		y += rowH
		return ed
	}

	wifiPlaceholder := "Loading Wi-Fi adapters..."
	if curCfg.WifiDeviceID != "" {
		wifiPlaceholder = fmt.Sprintf("Saved Wi-Fi [%s] (loading...)", curCfg.WifiDeviceID)
	}
	btPlaceholder := "Loading Bluetooth adapters..."
	if curCfg.BtDeviceID != "" {
		btPlaceholder = fmt.Sprintf("Saved Bluetooth [%s] (loading...)", curCfg.BtDeviceID)
	}

	st.wifiCombo = addComboRow("Wi-Fi Adapter", ctrlIDWifiCombo, wifiPlaceholder)
	st.btCombo = addComboRow("Bluetooth Adapter", ctrlIDBtCombo, btPlaceholder)
	y += 6

	st.enDelayEdit = addEditRow("Wake Enable Delay (sec)", curCfg.EnableDelay)
	st.lidDispEdit = addEditRow("Lid Close Display Off (min)", curCfg.LidDisplayDelay)
	st.lidHibEdit = addEditRow("Lid Close Hibernate (min)", curCfg.LidHibernateDelay)
	st.idleSsEdit = addEditRow("Idle Screensaver - Battery (min)", curCfg.IdleScreensaverDelay)
	st.idlePlugSsEdit = addEditRow("Idle Screensaver - Plugged In (min)", curCfg.IdlePluggedScreensaverDelay)
	st.idleDispEdit = addEditRow("Idle Display Off - Battery (min)", curCfg.IdleDisplayDelay)
	st.idlePlugDispEdit = addEditRow("Idle Display Off - Plugged In (min)", curCfg.IdlePluggedDisplayDelay)
	st.idleHibEdit = addEditRow("Idle Hibernate - Battery (min)", curCfg.IdleHibernateDelay)
	st.idlePlugHibEdit = addEditRow("Idle Hibernate - Plugged In (min)", curCfg.IdlePluggedHibernateDelay)
	st.netThreshEdit = addEditRow("Network Activity Threshold (KB/s)", curCfg.NetworkThresholdKBps)
	st.gpuThreshEdit = addEditRow("GPU 3D / Video Decode Threshold (%)", curCfg.GPUThresholdPct)

	y += 4
	createCtrl(staticClass, "Note: Use -1 to disable any timer. Net is RX+TX KB/s; GPU is 3D / Video Decode %.", 0, SS_LEFT, marginX, y, clientW-2*marginX, 18, 0, st.uiFont)
	y += 24

	addCheck := func(text string, id uintptr, checked bool) syscall.Handle {
		chk := createCtrl(buttonClass, text, 0, BS_AUTOCHECKBOX|WS_TABSTOP, marginX, y, clientW-2*marginX, 22, id, st.uiFont)
		setChecked(chk, checked)
		y += 24
		return chk
	}

	st.startupCheck = addCheck("Start Sleep Helper on Windows login", ctrlIDStartup, checkStartup())
	st.lockCheck = addCheck("Lock workstation when display turns off", ctrlIDLock, curCfg.LockOnDisplayOff)
	st.netIdleCheck = addCheck("Prevent idle sleep during network activity", ctrlIDNetIdle, curCfg.PreventSleepOnNetwork)
	st.netLidCheck = addCheck("Delay lid-close hibernate during network activity", ctrlIDNetLid, curCfg.DelayLidHibernateOnNetwork)
	st.gpuIdleCheck = addCheck("Prevent screensaver && sleep during GPU 3D / Video Decode", ctrlIDGpuIdle, curCfg.PreventSleepOnGPU)

	y += 8
	st.powerStateLabel = createCtrl(staticClass, "Sleep States: Checking powercfg /a...", 0, SS_LEFT|SS_CENTERIMAGE, marginX, y, clientW-2*marginX, 20, 0, st.uiFont)
	y += 24
	st.applyPowerBtn = createCtrl(buttonClass, "Apply S0 Network Disconnected && Enable Hibernate", 0, BS_PUSHBUTTON|WS_TABSTOP, marginX, y, clientW-2*marginX, 28, ctrlIDApplyPower, st.uiFont)
	y += 38

	createCtrl(buttonClass, "Open Log", 0, BS_PUSHBUTTON|WS_TABSTOP, marginX, y, 120, 30, ctrlIDOpenLog, st.uiFont)
	createCtrl(buttonClass, "Save && Apply", 0, BS_DEFPUSHBUTTON|WS_TABSTOP, clientW-marginX-130, y, 130, 30, ctrlIDSave, st.uiFont)
	y += 38

	st.statusLabel = createCtrl(staticClass, formatSettingsStatusText(), 0, SS_CENTER|SS_CENTERIMAGE, marginX, y, clientW-2*marginX, 20, 0, st.uiFont)
	y += 28

	// Compute outer window size from desired client rect and center on screen
	rc := RECT{Left: 0, Top: 0, Right: sc(clientW), Bottom: sc(y)}
	adjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), style, 0, 0)
	winW := rc.Right - rc.Left
	winH := rc.Bottom - rc.Top

	screenW, _, _ := getSystemMetrics.Call(SM_CXSCREEN)
	screenH, _, _ := getSystemMetrics.Call(SM_CYSCREEN)
	posX := (int32(screenW) - winW) / 2
	posY := (int32(screenH) - winH) / 2
	if posX < 0 {
		posX = 0
	}
	if posY < 0 {
		posY = 0
	}

	setWindowPos := user32.NewProc("SetWindowPos")
	setWindowPos.Call(hwndRaw, 0, uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH), 0x0004) // SWP_NOZORDER

	showWindow.Call(hwndRaw, SW_SHOW)
	updateWindow.Call(hwndRaw)
	setForegroundWindow.Call(hwndRaw)

	// Refresh live network status every 2 seconds while settings window is open
	wakeIdleMonitor()
	setTimer.Call(hwndRaw, 1, 2000, 0)

	// Fetch Wi-Fi & Bluetooth adapters in background so window opens instantaneously
	go func(targetHwnd syscall.Handle, state *settingsWindowState) {
		wifiOpts := getWifiOptions()
		btOpts := getBtOptions()

		state.adaptersMu.Lock()
		state.fetchedWifiOpts = wifiOpts
		state.fetchedBtOpts = btOpts
		state.adaptersMu.Unlock()

		postMessage.Call(uintptr(targetHwnd), WM_APP_ADAPTERS_LOADED, 0, 0)
	}(hwnd, st)

	// Query Windows sleep states (powercfg /a) in background
	go func(targetHwnd syscall.Handle, state *settingsWindowState) {
		ps := queryPowerSleepStates()

		state.powerStateMu.Lock()
		state.powerState = ps
		state.powerStateMu.Unlock()

		postMessage.Call(uintptr(targetHwnd), WM_APP_POWER_STATES_LOADED, 0, 0)
	}(hwnd, st)

	var m MSG
	for {
		ret, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if ret == 0 || ret == ^uintptr(0) {
			break
		}
		if handled, _, _ := isDialogMessage.Call(hwndRaw, uintptr(unsafe.Pointer(&m))); handled == 0 {
			translateMessage.Call(uintptr(unsafe.Pointer(&m)))
			dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}

	settingsWinLock.Lock()
	settingsHwnd = 0
	settingsWinOpen = false
	settingsState = nil
	settingsWinLock.Unlock()
	wakeIdleMonitor()
}

// --- Windows Efficiency Mode (EcoQoS) & DPI Initialization ---
func enableEfficiencyMode() {
	if err := setProcessInformation.Find(); err != nil {
		return
	}
	hProc, _, _ := getCurrentProcess.Call()
	state := PROCESS_POWER_THROTTLING_STATE{
		Version:     PROCESS_POWER_THROTTLING_CURRENT_VERSION,
		ControlMask: PROCESS_POWER_THROTTLING_EXECUTION_SPEED | PROCESS_POWER_THROTTLING_IGNORE_TIMER_RESOLUTION,
		StateMask:   PROCESS_POWER_THROTTLING_EXECUTION_SPEED | PROCESS_POWER_THROTTLING_IGNORE_TIMER_RESOLUTION,
	}
	ret, _, _ := setProcessInformation.Call(
		hProc,
		ProcessPowerThrottling,
		uintptr(unsafe.Pointer(&state)),
		unsafe.Sizeof(state),
	)
	if ret == 0 {
		// Fallback for older Windows 10 builds without IGNORE_TIMER_RESOLUTION
		state.ControlMask = PROCESS_POWER_THROTTLING_EXECUTION_SPEED
		state.StateMask = PROCESS_POWER_THROTTLING_EXECUTION_SPEED
		setProcessInformation.Call(
			hProc,
			ProcessPowerThrottling,
			uintptr(unsafe.Pointer(&state)),
			unsafe.Sizeof(state),
		)
	}
}

func enableDPIAwareness() {
	if err := setProcessDpiAwarenessContext.Find(); err == nil {
		setProcessDpiAwarenessContext.Call(DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2)
		return
	}
	if err := setProcessDPIAware.Find(); err == nil {
		setProcessDPIAware.Call()
	}
}

// --- Main Entrypoint ---
func main() {
	// Lock OS thread so gogpu/systray's HWND_MESSAGE window and Run() message loop stay on the same thread.
	runtime.LockOSThread()

	enableEfficiencyMode()
	enableDPIAwareness()
	loadConfig()
	logMsg("Sleep Helper Started.")

	// Launch background monitoring services
	go startWin32MessagePump()
	go startIdleMonitor()

	// Build crisp light & dark mode icons in pure Go
	lightIconPNG := makeTrayIconPNG(color.RGBA{R: 30, G: 41, B: 59, A: 255})   // Dark slate for light taskbar
	darkIconPNG := makeTrayIconPNG(color.RGBA{R: 226, G: 232, B: 240, A: 255}) // Soft light for dark taskbar

	tray := systray.New()

	menu := systray.NewMenu()
	menu.Add("Settings", func() {
		showSettingsWindow()
	})
	menu.Add("Open Log", func() {
		openLogFile()
	})
	menu.AddSeparator()
	menu.Add("Quit", func() {
		logMsg("Shutting down Sleep Helper.")
		hideScreensaver()
		tray.Remove()
	})

	tray.SetIcon(lightIconPNG).
		SetDarkModeIcon(darkIconPNG).
		SetTooltip("Sleep Helper").
		SetMenu(menu).
		OnClick(func() {
			showSettingsWindow()
		}).
		Show()

	if err := tray.Run(); err != nil {
		logMsg("Systray error: %v", err)
	}
}
