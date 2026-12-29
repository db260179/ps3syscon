# ps3syscon
PS3 syscon guide and fault finding

## Linux users
Works with Python 2.7 or Python 3 — Python 3 is recommended (Python 2 is
end-of-life) - [Linux/ps3_syscon_uart_script.py](/Linux/ps3_syscon_uart_script.py)

## Windows users 
  - [Windows/SysconReader/readme.md](/Windows/SysconReader/readme.md)
  - [Windows/syscon.ps1](Windows/syscon.ps1) (PowerShell script)
    - Tested on Windows PowerShell 5.1 and PowerShell Core 7.2
    - Same syntax as the Python script
    - **Sherwood syscons not guaranteed to be working**
  - Standalone python script requires 'pyserial' and 'pycryptodomex' modules to work (Windows 7+)

## Any OS (python3-tk)

The Python GUI version of the uart script lives in [python-gui/](/python-gui/).
Current version: [python-gui/v3/ps3_syscon_gui.py](/python-gui/v3/ps3_syscon_gui.py)
(v1 and v2 are deprecated — kept for reference only).

### v3 features

- All syscon serial modes: `CXR`, `SW`, `CXRF` (baud is fixed per mode: 57600 / 57600 / 115200)
- Optional AES auth handshake (Auth button) for SW mode
- Serial I/O runs on a background thread — the UI never freezes on timeouts
- Tabbed command groups (Status / Fan / Errlog / Eeprom / Power / Misc)
- Colour-coded console with a live text filter
- Command history (Up/Down arrows in the input box)
- Full 38-command scan with progress, stop-on-first-failure, and a saved report file
- Confirmation dialog before destructive commands (`w`, `W8`, `eeprominit`, `setduty`, `shutdown`, `clear_err`)

### Requirements

- Python 3.8 or newer (3.10+ recommended)
- tkinter
- `pyserial` and `pycryptodomex` Python modules

### Install

Debian/Ubuntu:

```
sudo apt-get install python3-tk python3-pip
pip3 install pyserial pycryptodomex
```

Fedora (system Python is externally managed, so use a venv):

```
sudo dnf install python3 python3-tkinter python3-pip
python3 -m venv ~/.venvs/ps3syscon
~/.venvs/ps3syscon/bin/pip install pyserial pycryptodomex
~/.venvs/ps3syscon/bin/python python-gui/v3/ps3_syscon_gui.py
```

Windows: tkinter ships with the standard Python installer from
<https://www.python.org/> — leave the "tcl/tk and IDLE" option checked
(default) when installing Python, then:

```
pip install pyserial pycryptodomex
```

Note: `pip install tkinter` does NOT work on Windows — tkinter is part of
the Python installation, not a pip package. If `import tkinter` fails,
re-run the Python installer and choose "Modify" with tcl/tk enabled.

macOS:

```
brew install python-tk
pip3 install pyserial pycryptodomex
```

### Run

```
python3 python-gui/v3/ps3_syscon_gui.py
```

Pick a serial port (Refresh to rescan), choose the mode, then Connect.
Commands can be sent from the input box or the tabbed buttons on the right.

## Any OS (Go / Fyne)

A native desktop GUI written in Go with [Fyne](https://fyne.io) — a port of
the Python Tk GUI with the same protocol and command set, but no Python
required. It adds a freely resizable window with **user-draggable dividers
between the panels**, a command panel that reflows to fit the width, and
serial I/O off the UI thread.

Quick start:

```
cd go-gui
go build -tags x11 -o ps3syscon-gui .   # X11; drop the tag on a Wayland desktop
./ps3syscon-gui
```

Full requirements (Go + cgo, X11/Wayland system packages), build options,
usage and troubleshooting: [go-gui/README.md](/go-gui/README.md).

## Docker

Prefer not to install anything on the host? Run the GUI in a container
with serial-port and X11 access:

```
docker/run.sh
```

See [docker/README.md](/docker/README.md) for serial-port mapping,
`dialout` group setup and X11 troubleshooting.

## Troubleshooting

- **`Permission denied` opening the port (Linux)** — your user is not in
  the `dialout` group:
  `sudo usermod -aG dialout $USER`, then log out and back in.
- **No reply from syscon** — check the mode matches the console you have
  wired (CXR = internal console, SW/CXRF = external). Baud is fixed per
  mode (57600 for CXR/SW, 115200 for CXRF) — it is not user-configurable.
- **`[Errno 2] No such file or directory`** — the port name is wrong;
  click Refresh in the GUI or re-run `ls /dev/tty*` (Linux) /
  `Get-SerialPort` (Windows).
- **Garbled / partial replies** — a marginal USB-serial cable or adapter.
  FTDI-based adapters are the most reliable for this.
- **Auth fails in SW mode** — the PS3 must be in the correct power state;
  try again after a full power cycle.

## Error codes

The syscon error log (`ERRLOG GET` / `errlog`) records fault codes during
the power-on sequence. Full reference, including the code structure,
categories and every recorded code with its meaning:

[Other-Docs/Syscon-Error-Codes.md](/Other-Docs/Syscon-Error-Codes.md)
