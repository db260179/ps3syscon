# PS3 Syscon GUI (Go / Fyne)

A native desktop GUI for PS3 syscon serial consoles, written in Go with
[Fyne](https://fyne.io). It is a port of the Python Tk GUI
([`python-gui/v3`](../python-gui/v3/)) — same protocol, same command set, same
workflow — but with a resizable window, a reflowing command panel and serial
I/O off the UI thread.

The command tables and the protocol are from
[db260179/ps3syscon](https://github.com/db260179/ps3syscon) (PS3-Uart-Guide-V2).

---

## What it does

- **Three serial modes** — `CXR`, `SW`, `CXRF` (baud is fixed per mode, see
  [Modes](#modes)).
- **Optional AES auth handshake** (the **Auth** button) for the external
  console modes.
- **Tabbed command panels** — *External (CXR)* and *Internal (CXRF / SW)* —
  with a live **filter** box. Buttons reflow into as many columns as fit the
  panel width, so nothing squishes when you resize the window.
- **Colour-coded console** with a command input box, **history** (Up/Down
  arrows), **Clear** and **Save** (to a file).
- **Full diagnostic scan** (the **Scan** button): sends a long read-only
  command list in sequence, stops on the first failure, and saves a report.
- **Confirmation before risky commands** — commands that write, erase or affect
  power/cooling are shown in red and ask before sending.
- **Settings persist** between runs (port, mode, filter, window size, and the
  divider positions between the panels).
- **Serial I/O runs in goroutines** — the UI never freezes on timeouts.

---

## Requirements

### Go + cgo

Fyne uses cgo, so you need a C compiler and `CGO_ENABLED=1` (the default).

```sh
go version        # Go 1.21+ (this module is built with Go 1.26)
gcc --version
```

### System packages (Linux)

Fyne needs a C compiler, OpenGL, and the headers for the **display backend**
you build for (X11 or Wayland).

**Common (both backends):**

```sh
# Fedora
sudo dnf install golang gcc make mesa-libGL-devel mesa-libEGL-devel
# Debian / Ubuntu
sudo apt-get install golang gcc make libgl1-mesa-dev
```

**X11 backend** — build with `-tags x11`:

```sh
# Fedora
sudo dnf install libX11-devel libXcursor-devel libXrandr-devel \
  libXinerama-devel libXi-devel libXxf86vm-devel
# Debian / Ubuntu
sudo apt-get install xorg-dev
```

**Wayland backend** — build with no tag. A missing
`wayland-client-core.h` means these are not installed:

```sh
# Fedora (the -devel packages pull in the wayland/libxkbcommon runtime libs)
sudo dnf install wayland-devel libxkbcommon-devel
# Debian / Ubuntu
sudo apt-get install libwayland-dev libxkbcommon-dev
```

On **macOS** the X11 headers are not needed; `go build` works out of the box
after installing Go. On **Windows** install MSVC (via Visual Studio Build
Tools) and the same `go build` works.

---

## Build

From the `go-gui/` directory:

```sh
cd go-gui
go build -tags x11 -o ps3syscon-gui .
```

The `x11` tag selects the X11 GLFW backend. On a **Wayland** desktop, drop the
tag (Fyne uses Wayland by default there):

```sh
go build -o ps3syscon-gui .
```

> The compiled binary `ps3syscon-gui` is a build artifact and is listed in
> `.gitignore` — don't commit it.

Run the test suite (protocol package):

```sh
go test -tags x11 ./...
```

---

## Run

```sh
./ps3syscon-gui
```

The window opens at 1120×660 (or the size you last used). The dark theme is
set in code.

---

## Using the GUI

1. **Pick a port** — click **Refresh** to rescan, then choose a serial port
   from the dropdown (e.g. `/dev/ttyUSB0`). A manually configured port from a
   previous run stays selectable even if it isn't currently visible.
2. **Choose the mode** — `CXR`, `SW` or `CXRF` (see [Modes](#modes)).
3. **Connect** — opens the port at the mode's baud rate. The button flips to
   **Disconnect** and the port/mode selectors lock.
4. **(External modes) Auth** — runs the AES auth handshake. The status line
   shows `Auth OK` on success.
5. **Send commands** — either type them in the input box and press **Send** /
   Enter, or click a command button on the right.
6. **Scan** — sends the full read-only diagnostic list for the current mode and
   offers to save the report.

The status bar (bottom) shows the connection state and a hint for the command
under the cursor.

### Command buttons

- **Red buttons are risky** — they write, erase, stop something important or
  have unclear effects. Clicking one shows a confirmation dialog before
  sending.
- **Buttons ending in `…` need arguments** — clicking one fills the input box
  (e.g. `ERRLOG GET …` → `ERRLOG GET `) so you can type the rest, then press
  **Send**.
- **Filter box** — type to narrow the visible commands (matched against the
  command text and its hint); empty groups disappear.
- **History** — Up/Down arrows in the input box walk your command history.

### Console

- Sent commands are shown in the accent colour; replies are colour-coded
  (errors red, `OK`/auth success green, system notes dimmed).
- **Clear** empties the console; **Save** writes it to a file.
- The console keeps the most recent 500 lines.

---

## Modes

| Mode | Baud  | Command tab          | Notes                                   |
|------|-------|----------------------|-----------------------------------------|
| `CXR`  | 57600  | External (CXR)       | External console framing                |
| `SW`   | 57600  | Internal (CXRF / SW) | Switch mode; scan uses the internal list|
| `CXRF` | 115200 | Internal (CXRF / SW) | Auth handshake uses `scopen`/`scasv2`   |

Baud is fixed per mode and not user-configurable. Make sure the mode matches
the console you have wired — a mismatch gives no replies. See the root
[README](../README.md) for wiring and the [error-code
reference](../Other-Docs/Syscon-Error-Codes.md) for reading the error log.

---

## Settings

Persisted to `~/.config/ps3syscon/gui.json` (written on exit):

```json
{
  "port": "/dev/ttyUSB0", "mode": "CXR", "filter": "",
  "geometry": "1120x660",
  "top_split": 0.13, "main_split": 0.95, "h_split": 0.55
}
```

The `*_split` values are the divider positions (0–1); they're restored on
startup so your layout sticks between runs. An older `gui.json` without them
loads fine and falls back to the defaults.

---

## Project layout

```
go-gui/
├── main.go        # entry point: window, dark theme, geometry, lifecycle
├── app.go         # the GUI: layout, connect/auth/scan, console, history
├── commands.go    # command tables (external + internal), risky set, scan lists
├── settings.go    # load/save of port, mode, filter, window size
└── syscon/        # the protocol package (no GUI dependency)
    ├── syscon.go      # framing, checksums, AES auth handshake, mode decode
    ├── serial.go      # go.bug.st/serial backend + port enumeration
    └── syscon_test.go # protocol test suite
```

The `syscon` package is pure protocol (it only needs a `Port` interface), so it
is unit-testable without hardware and is independent of the GUI.

---

## Troubleshooting

- **`Permission denied` opening the port (Linux)** — your user isn't in the
  `dialout` group: `sudo usermod -aG dialout $USER`, then log out and back in.
- **No reply from syscon** — the mode must match the console you wired
  (CXR vs SW/CXRF). Baud is fixed per mode.
- **`No such file or directory`** — wrong port name. Click **Refresh** or
  `ls /dev/tty*`.
- **Garbled / partial replies** — marginal USB-serial cable or adapter;
  FTDI-based adapters are the most reliable.
- **Auth fails** — the PS3 must be in the right power state; try again after a
  full power cycle.
- **Blank window / GL errors** — install the X11/GL dev packages above; on a
  Wayland session build without the `x11` tag.
