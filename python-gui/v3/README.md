# v3 GUI

Run:

```
pip install pyserial pycryptodomex
python3 ps3_syscon_gui.py
```

Requires Python 3.8+ and tkinter (see [../README.md](../README.md) for
per-OS install steps).

## Command reference

Commands come from the PS3-Uart-Guide (db260179/ps3syscon). Buttons with a
`…` suffix only fill the input box — add the arguments and press Send.
Destructive commands ask for confirmation.

### Internal console (CXR mode, lowercase)

**Status / errors**

| Command | What it does |
|---------|--------------|
| `help` | Syscon help screen |
| `errlog` / `lasterrlog` / `geterrlog [id]` | Full error log / last error since boot / one entry |
| `disp_err` | Display errors |
| `clear_err last\|eeprom\|all` | Clear error log (confirmations required) |
| `clearerrlog` | Clear error log |
| `becount` | Bringup/shutdown count and power-on time |
| `bestat` | BE status |
| `version` / `revision` / `hversion` | Firmware version / soft ID / platform ID |
| `bsn` / `boardconfig` | Board serial number / board configuration |
| `powerstate` / `powupcause` | Power state / power-up cause |
| `bstatus` | HDMI-related status |
| `getrtc` / `rtcreset` | Read clock / reset clock |
| `csum` | Firmware checksum |
| `poll` / `task` | Poll log / list tasks |
| `trace [args]` | Trace (use `help` for options) |
| `startlogerrtsk` / `stoplogerrtsk` | Start/stop error log task |
| `restartlogerrtoeep` / `stoplogerrtoeep` | Resume/stop error logging to EEPROM |

**Power**

| Command | What it does |
|---------|--------------|
| `bringup` | Turn PS3 on |
| `shutdown` | Turn PS3 off (confirmation required) |
| `powersw` / `resetsw` / `ejectsw` | Power / reset / eject switch |
| `halt` | Halt syscon |
| `syspowdown 0 0 0` | System power down |
| `bepgoff` | BE power grid off |
| `powbtnmode [0/1]` | Power button mode |
| `buzz [freq]` / `buzzpattern [freq] [pattern] [count]` | Buzzer |
| `bootbeep stat` / `bootbeep on\|off` | Boot beep state / toggle |
| `ledmode [id] [id]` | LED mode |

**Fans / thermal**

| Command | What it does |
|---------|--------------|
| `tmp [zone]` | Temperature per zone |
| `tsensor [sensor]` | Raw temperature per sensor |
| `tzone` | Thermal zones |
| `duty get/set…` | Fan duty |
| `fantbl get/set/gettable/settable…` | Fan table |
| `fanconpolicy get/set/getini/setini` | Fan control policy |
| `fanconmode get` | Fan control mode |
| `trp` / `hyst` / `tshutdown` / `tshutdowntime [time]` | Thermal trip point / hysteresis / shutdown temp / shutdown time |
| `thermfatalmode canboot\|cannotboot` | Thermal fatal behaviour |
| `therrclr` | Clear thermal register |
| `ltstest get/set be\|rsx` | LTS test |
| `fandiag` | Fan test |

**Memory / EEPROM**

| Command | What it does |
|---------|--------------|
| `eepcsum` | EEPROM checksum state |
| `eepromcheck [id]` / `eeprominit [id]` | Check / initialise EEPROM (init needs confirmation) |
| `r` / `r16` / `r32` / `r64` / `r64d [offset] [length]` | Read EEPROM |
| `w` / `w16` / `w32` / `w64 [offset] [value]` | Write EEPROM (confirmation required) |
| `rbe` / `wbe [offset] [value]` | Read / write BE |
| `rrsxc` / `wrsxc [offset] [value]` | Read / write RSX config |
| `patchcsum` / `patchvereep` / `patchverram` / `printpatch` | Patch checksum / version (EEPROM, RAM) / print patch |
| `firmud` | Firmware update |

**Diagnostics / other**

| Command | What it does |
|---------|--------------|
| `diag` | Diagnostics (send with no args for help) |
| `hdmi` / `hdmiid` / `hdmiid2` | HDMI info / IDs |
| `dve help\|set\|save\|show` | DVE |
| `xdrdiag start\|info\|result` / `xiodiag` | XDR / XIO diagnostics |
| `devpm ata\|pci\|pciex\|rsx` | Device power management |
| `portscan [port]` | Port scan |
| `comm` / `commt help\|start\|stop\|send` | Communication mode / comm test |
| `cp ready\|busy\|reset\|beepremote…` | CP state |
| `bepkt show\|set\|unset\|mode\|debug\|help` | BE packet |
| `printmode [0-3]` | Print mode |
| `LS` | LabStation mode |
| `wmmto get` | Watchdog timeout |
| `send [args]` / `recv` / `xrcv` | Send / receive / Xmodem receive |
| `scopen` / `scclose` / `scasv2` / `scagv2` | Auth related |
| `osbo` | Unknown; sets 0x2000F60 |

### External console (SW / CXRF mode, uppercase)

**Status / errors**

| Command | What it does |
|---------|--------------|
| `VER` | Syscon version |
| `ERRLOG GET 00` / `ERRLOG GET [index]` | Read error log entry (00–1F) |
| `ERRLOG START` / `ERRLOG STOP` / `ERRLOG CLEAR` | Start / stop / erase error logging |
| `CID GET` / `ECID GET` / `VID GET` | CID / ECID / VID |
| `REV SB` | Southbridge revision |
| `SPU INFO` | SPU info |
| `KSV` | KSV |
| `PORTSTAT` | Port status |
| `AUTHVER GET` / `AUTHVER SET [value]` | Read / set auth version |

**Power**

| Command | What it does |
|---------|--------------|
| `BOOT MODE [args]` | Boot mode |
| `BOOT CONT` | Continue boot |
| `BOOTENABLE [args]` | Boot enable |
| `SHUTDOWN` / `HALT` | Shut down / halt syscon (confirmation required) |
| `BUZ [args]` | Buzzer |

**Fans**

| Command | What it does |
|---------|--------------|
| `FAN GETPOLICY [args]` / `FAN SETPOLICY [args]` | Read / set fan policy |
| `FAN GETDUTY [args]` / `FAN SETDUTY [args]` | Read / set fan duty (set needs confirmation) |
| `FAN START` / `FAN STOP` | Start / stop fan control |
| `SERVFAN [args]` | Service fan |

**Memory / EEPROM**

| Command | What it does |
|---------|--------------|
| `EEP GET 3961 01` | Read internal-mode flag |
| `EEP GET [offset] [length]` | Read EEPROM |
| `EEP SET [offset] [length] [value]` | Write EEPROM (confirmation required) |
| `EEP INIT` | Initialise EEPROM (confirmation required) |
| `PDAREA GET/SET [args]` / `CSAREA GET/SET [args]` | PD / CS area |
| `R8` / `R16` / `R32 [address]` | Read 8/16/32-bit register |
| `W8` / `W16` / `W32 [address] [value]` | Write 8/16/32-bit register (confirmation required) |
| `RBE` / `WBE [address] [value]` | Read / write BE |
