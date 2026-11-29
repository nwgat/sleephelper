# Sleep Helper

A lightweight, pure-Go Windows system tray utility for laptops that manages lid-close actions, multi-stage idle power states, Wi-Fi/Bluetooth radio toggling around hibernation, and network-aware sleep prevention.

## Features

- **Lid-Close Power Management** — Listens directly to Windows `GUID_LIDSWITCH_STATE_CHANGE` hardware notifications to turn off the display and/or hibernate after configurable delays. Opening the lid cancels any pending lid-close actions and re-enables radios.
- **Separate Battery & Plugged-In Idle Stages** — Independently configure three progressive idle stages for both battery and AC power:
  1. **Black Screensaver** — A pure-Win32 fullscreen black window spanning all monitors, dismissed on mouse or keyboard input.
  2. **Display Off** — Turns off the monitor (`SC_MONITORPOWER`) with an option to lock the workstation (`LockWorkStation`).
  3. **Hibernate** — Disables configured Wi-Fi/Bluetooth adapters and hibernates via `shutdown.exe /h`.
- **Wi-Fi & Bluetooth Radio Toggling** — Automatically disables your selected Wi-Fi and Bluetooth PnP devices before hibernating and re-enables them on lid open or resume (with an optional wake delay).
- **Network-Aware Sleep Prevention** — Monitors combined physical RX + TX throughput via `iphlpapi.dll` (`GetIfTable2`, excluding loopback and filter interfaces) to keep Windows awake (`SetThreadExecutionState`) and defer idle hibernation—and optionally lid-close hibernation—while active transfers exceed a configurable KB/s threshold.
- **GPU 3D / Video Decode & Fullscreen D3D Detection** — Monitors Windows GPU Engine performance counters (`pdh.dll` `\GPU Engine(*)\Utilization Percentage` for `3D` and `VideoDecode`/`VideoCodec` engines) plus exclusive fullscreen Direct3D state (`SHQueryUserNotificationState`) to defer screensaver, display off, and hibernation while gaming, watching hardware-decoded video, or using streaming clients like Steam Remote Play.
- **Low Overhead & Battery Friendly** —
  - Enables Windows Efficiency Mode (EcoQoS) via `SetProcessInformation`.
  - Uses an adaptive sleep loop that wakes only when needed.
  - Arms Raw Input (mouse & keyboard) only after 15 seconds of inactivity (0 Hz overhead during active use) and disarms immediately on activity.
  - Keeps network and GPU polling dormant while you are actively using the PC.
- **Native Win32 Tray & Settings UI** —
  - Light/dark-mode crescent moon tray icon generated in pure Go.
  - DPI-aware native Win32 Settings window with live network and GPU status, automatic Wi-Fi/Bluetooth adapter discovery, and a Windows login startup toggle (`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`).

## Requirements

- **OS:** Windows 10 / 11 (64-bit `amd64`)
- **Hibernation:** Must be enabled in Windows (`powercfg /h on`) for hibernation actions to work.
- **Administrator Privileges:** Required for PowerShell `Disable-PnpDevice` / `Enable-PnpDevice` to toggle Wi-Fi and Bluetooth adapters.
- **Go:** Go 1.26+ (to build from source).

## Building

Build a standalone, dependency-free Windows GUI binary (`CGO_ENABLED=0`) using the included build scripts:

**Linux / macOS / Git Bash:**
```sh
./build.sh
```

**Windows (PowerShell):**
```powershell
.\build.ps1
```

**Manual build:**
```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H windowsgui" -o sleephelper.exe main2.go
```

To run the test suite on Windows:
```sh
go test -v ./...
```

## Usage

1. Run `sleephelper.exe` (elevated as Administrator if you use automatic Wi-Fi/Bluetooth toggling).
2. Click the crescent moon icon in the system tray—or right-click and choose **Settings**—to select your Wi-Fi/Bluetooth adapters, set timers, configure network/GPU thresholds, and optionally enable **Start Sleep Helper on Windows login**.
3. Right-click the tray icon and choose **Open Log** to view `sleephelper.log` in Notepad, or **Quit** to exit.

> **Tip:** If you want Sleep Helper to control lid-close and idle hibernation, set Windows' built-in **"When I close the lid"** action to **Do nothing** so Windows does not suspend before Sleep Helper runs its sequence.

## Configuration

Settings are saved to `config.json` in the same working directory as `sleephelper.exe` when you click **Save & Apply**. You can also edit `config.json` directly before starting the app.

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `enable_delay` | `int` (sec) | `0` | Delay in seconds before re-enabling Wi-Fi/Bluetooth radios after wake or lid open. |
| `lid_display_delay` | `int` (min) | `-1` | Minutes after lid close to turn off the display (`0` = immediate, `-1` = disabled). |
| `lid_hibernate_delay` | `int` (min) | `0` | Minutes after lid close to disable radios and hibernate (`0` = immediate, `-1` = disabled). |
| `idle_screensaver_delay` | `int` (min) | `2` | Idle minutes on battery before activating the black screensaver (`-1` = disabled). |
| `idle_display_delay` | `int` (min) | `5` | Idle minutes on battery before turning off the display (`-1` = disabled). |
| `idle_hibernate_delay` | `int` (min) | `15` | Idle minutes on battery before disabling radios and hibernating (`-1` = disabled). |
| `idle_plugged_screensaver_delay` | `int` (min) | `5` | Idle minutes while plugged in before activating the black screensaver (`-1` = disabled). |
| `idle_plugged_display_delay` | `int` (min) | `15` | Idle minutes while plugged in before turning off the display (`-1` = disabled). |
| `idle_plugged_hibernate_delay` | `int` (min) | `-1` | Idle minutes while plugged in before disabling radios and hibernating (`-1` = disabled). |
| `wifi_device_id` | `string` | `"VEN_14C3&DEV_0616"` | PnP `InstanceId` of the Wi-Fi adapter to toggle (selectable via the Settings UI). |
| `bt_device_id` | `string` | `"VID_0489&PID_E0F5"` | PnP `InstanceId` of the Bluetooth adapter to toggle (selectable via the Settings UI). |
| `lock_on_display_off` | `bool` | `true` | Lock the Windows workstation when Sleep Helper turns off the display. |
| `prevent_sleep_on_network` | `bool` | `true` | Keep the system awake and defer idle hibernation while network throughput meets or exceeds `network_threshold_kbps`. |
| `network_threshold_kbps` | `int` (KB/s) | `50` | Combined physical download + upload threshold in KB/s for network activity detection. |
| `delay_lid_hibernate_on_network` | `bool` | `false` | Wait for network traffic to drop below `network_threshold_kbps` (and remain idle for 30s) before hibernating on lid close. |
| `prevent_sleep_on_gpu` | `bool` | `true` | Keep the display and system awake and defer screensaver, display off, and hibernation (both idle and lid-close) during GPU 3D / Video Decode or exclusive fullscreen D3D activity. |
| `gpu_threshold_percent` | `int` (%) | `5` | GPU 3D or Video Decode utilization percentage threshold (`0` disables threshold check, leaving only fullscreen D3D detection). |

## Logging

Runtime events (lid state changes, idle transitions, network sleep deferrals, radio toggles, and errors) are written with timestamps to `sleephelper.log` in the working directory.

## License

This project is licensed under the GNU General Public License v3.0 — see [LICENSE](LICENSE) for details.