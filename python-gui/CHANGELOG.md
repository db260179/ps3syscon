# Changelog

## v3 — current

Single-file tkinter GUI (`v3/ps3_syscon_gui.py`).

- Protocol layer extracted into a testable `Syscon` class (framing,
  checksums, CXR chunking, SW `SETCMDLONG` long-command handshaking)
- All serial I/O moved to a worker thread — the UI no longer blocks on
  timeouts (v2 froze the window for up to 5 s per command)
- Configurable per-command timeout (default 3 s)
- Tabbed command groups (Status / Fan / Errlog / Eeprom / Power / Misc)
  instead of one flat button wall
- Colour-coded console with a live text filter
- Command history (Up/Down arrows in the input box)
- Full 38-command scan: progress indicator, stop-on-first-failure,
  saved report file
- Confirmation dialog for destructive commands
- Risky-command detection shared between buttons and the input box

## v2 — deprecated

Single-file tkinter GUI plus a separate scan script
(`ps3_syscon_gui.py`, `ps3_syscon_gui_scan.py`).

- First single-file rewrite of the v1 two-file build
- Flat button layout, no console filter, no command history
- Serial I/O ran on the UI thread (window froze during long reads)

## v1 — deprecated

Original two-file build (`gui_ps3_syscon_uart_script.py` +
`gui_diag_serial.py`) with PyInstaller packaging.

- Prebuilt Linux/Windows executables in `/Linux` and `/Windows`
  (still in the repo for convenience, but built from v1 code)
- Kept for reference only
