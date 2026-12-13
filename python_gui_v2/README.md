# PS3 Syscon GUI

A single-file Python GUI for talking to the PS3 system controller (syscon) over UART, for hardware diagnosis and repair.

![Main window](screenshot.png)

- Command window with history, plus a button grid of documented commands
- Authentication with one click
- Read-only scan that saves a report you can share
- Confirmation before commands that write, erase or affect power or cooling

> **Warning:** wrong syscon writes can permanently brick a console. Use this at your own risk, on hardware you own.

**Status:** used on a real DYN-001 board in `SW` mode. `CXR` and `CXRF` modes have only been tested against a simulated syscon.

## What you need

- Python 3 with Tkinter
- A **3.3 V** USB-to-TTL serial adapter. Do not use a 5 V adapter or an RS-232 port.
- Fine wire and soldering gear to reach the syscon UART pads

## Install

```
pip install pyserial pycryptodomex
python ps3_syscon_gui.py
```

Install `pycryptodomex`, not `pycryptodome`: the script imports `Cryptodome`.

On Linux you may also need Tkinter and access to the serial port:

```
sudo apt install python3-tk
sudo usermod -aG dialout $USER   # log out and back in afterwards
```

## Wiring

| Adapter | Syscon |
|---|---|
| TX | RX |
| RX | TX |
| GND | GND |

Pad locations differ between boards. See the [connection point photos](https://github.com/db260179/ps3syscon/tree/master/PS3-Serial-Connection-Points). Solder and probe with mains power disconnected.

## Choosing a mode

| Board | Mode | Baud |
|---|---|---|
| Older fat consoles (COK-001 to DIA-002), external mode | `CXR` | 57600 |
| The same boards in internal mode | `CXRF` | 115200 |
| Later boards (VER-001 onward, including slims such as DYN-001) | `SW` | 57600 |

The board model is printed on the motherboard.

`CXRF` needs the DIAG pin grounded and a syscon EEPROM change that also requires a checksum fix. Read the [UART guide](https://github.com/db260179/ps3syscon/blob/master/PS3-Uart-Guide-V2.pdf) completely before attempting it.

## Using it

1. Plug in the adapter and give the console power.
2. Pick the port and mode, then click **Connect**. Use **Refresh** if the port is missing.
3. Click **Auth** and wait for `Auth successful`. Many commands are refused without it.
4. Click a button, or type a command and press Enter. Up and Down recall earlier commands.

### Buttons

| Label | What happens when clicked |
|---|---|
| `errlog` | Sends immediately |
| `r ...` | Fills the input box; add arguments, then press Enter |
| `! clearerrlog` | Asks for confirmation before sending |

Hover over a button to see a short description. The external tab is for `CXR`, the internal tab for `CXRF` and `SW`.

A button without `!` is not guaranteed to be safe. The marking is based on command names and descriptions.

### Scan

**Scan** sends a fixed list of read commands and help screens, then asks where to save the replies. It leaves out serial number and console ID commands. Check the file before you share it anyway.

## Reading replies

| Reply | Meaning |
|---|---|
| `OK 00000000` | Success |
| `NG F0000003` | Unknown command: your syscon does not have it |
| `NG F0000006` | Invalid argument |
| Other `NG` codes | Command refused; check the arguments and that you have authenticated |

Not every board supports every command. On a DYN-001 (version 1.11.0), for example, `errlog`, `bestat`, `powerstate`, `eepcsum` and `tzone` work, while `becount` and `lasterrlog` are unknown.

## Reading the error log

`SW` and `CXRF` use `errlog`. In `CXR` mode use `ERRLOG GET 00` (up to `1F`).

A code such as `A0093004` splits like this:

| Part | Meaning |
|---|---|
| `A0` | Prefix |
| `09` | Step of the power-on sequence at which it failed |
| `3004` | The error itself, here RSX core power failure |

Look up codes on the [PS3 Developer Wiki](https://psdevwiki.com/ps3/Syscon_Error_Codes). A timestamp of `FFFFFFFF` means no time was recorded.

The log keeps old errors. To see whether a fault is current: save the log, send `clearerrlog`, try `bringup` once, then run `errlog` again.

## Troubleshooting

| Problem | Try |
|---|---|
| `No module named 'Cryptodome'` | `pip install pycryptodomex` |
| `No module named 'tkinter'` | Install Tkinter (see Install) |
| Connection failed | Check the port name, close other serial programs, check permissions |
| `(no reply ...)` | Check TX/RX are crossed, common ground, the mode, and console power |
| `(bad frame or checksum)` | Wrong mode or baud rate, or a poor connection |
| `Auth failed` | Check the mode, power cycle the console and reconnect |

## Credits

The protocol and authentication code is adapted from [db260179/ps3syscon](https://github.com/db260179/ps3syscon). The command lists come from its UART guide. Error code information is from the PS3 Developer Wiki.
