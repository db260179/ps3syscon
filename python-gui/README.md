# Python GUI

Graphical front-ends for the PS3 syscon UART script, organised by version.

| Folder | Status |
|--------|--------|
| [`v3/`](v3/) | **Current** — use this one |
| [`v2/`](v2/) | Deprecated, kept for reference |
| [`v1/`](v1/) | Deprecated, kept for reference |

## v3 (current)

`v3/ps3_syscon_gui.py` — single-file tkinter GUI. Needs `pyserial` and
`pycryptodomex` (tkinter is part of the standard Python install):

```
pip install pyserial pycryptodomex
```

Full command reference: [v3/README.md](v3/README.md) · Version history:
[CHANGELOG.md](CHANGELOG.md)

Features:

- All four syscon serial modes: `CXR`, `SW`, `CXRF`, `SW (no auth)`
- Serial I/O on a worker thread — the UI never blocks on timeouts
- Tabbed command groups (Status / Fan / Errlog / Eeprom / Power / Misc)
- Colour-coded console with live text filter
- Command history (Up/Down arrows in the input box)
- Full 38-command scan with progress, stop-on-first-failure, and a
  saved report file
- Confirmation dialog for destructive commands
  (`w`, `W8`, `eeprominit`, `setduty`, `shutdown`, `clear_err`)

Run:

```
python3 v3/ps3_syscon_gui.py
```
