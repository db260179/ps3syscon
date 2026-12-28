# ps3syscon
PS3 syscon guide and fault finding

## Linux users  
Required Python 2 or Python 3 - [Linux/ps3_syscon_uart_script.py](/Linux/ps3_syscon_uart_script.py)

## Windows users 
  - [Windows/SysconReader/readme.md](/Windows/SysconReader/readme.md)
  - [Windows/syscon.ps1](Windows/syscon.ps1) (PowerShell script)
    - Tested on Windows PowerShell 5.1 and PowerShell Core 7.2
    - Same syntax as the Python script
    - **Sherwood syscons not guaranteed to be working**
  - Standalone python script requires 'pyserial' and 'pycryptodome' modules to work (Windows 7+)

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

## Without installing Python

Prebuilt binaries of the **deprecated v1 GUI** (kept for convenience; the
current v3 GUI requires Python — see above):

Linux 64bit - [Linux64_gui_ps3_syscon_uart_script](/Linux/Linux64_gui_ps3_syscon_uart_script)

Windows 64bit - [Windows64_gui_ps3_syscon_uart_script.exe](/Windows/Windows64_gui_ps3_syscon_uart_script.exe)

## Virtualbox environment

Pre setup Debian VM - [VirtualboxVM details](/VirtualboxVM/README.md) - Guide, Download links (md5sum)

## Typical recorded errors (errlog) in the syscon shell:

A = Fixed value

00-7F = Step number of power on sequence

80 = Poweron state

90 = Poweroff state

A0 = Power on immediatley after syscon reset

## Categories:

1 = System error
2 = Fatal error
3 = Fatal booting error
4 = Data error

------------------------------------------------

## Recorded errors:

A0022110 = MK I2C ERROR (OR OTHER CLOCK's ERRORS)

A0A02031 = Thermal monitor DI/DO not communicating to RSX (possible dead Diodes in RSX)

A0201B02 = RSX VRAM FAIL - Faulty vrams - Borked RSX VRAM, VDDIO reading on RSX is infinite - Dead RSX

A0201B01 = CELL - Low resistance on VDDIO (reading should be in megaohms), resistance readings near the tokins read higher than 4.5ohms = Dead core on the CELL

A0203010 = BE_INIT OR BE_POWGOOD OR CLOCK ERRORS

A0213011 =  BE_SPI CS ERROR

A0213013 = BE_SPI DI/DO ERROR - CELL not communicating to syscon via SPI (1.2V MC2_VDDIO and 1.2V BE_VCS no output) = Possible shorts on the line, check C4001 and trailing caps. Possible CELL dead?

A0232102 = IC6301 possible faulty - check other DC converters, caps etc in that power line from the schematics

A0003001 = POW_FAIL

A0302203 = SB_SPI DI/DO ERROR

A0313032 = SB_CLOCK OR INIT ERROR (can be related to the CELL solder balls not making proper connection and will most likely had previous errors like A0403034, A0404401) - check for voltages first!

A0401001 = BE VRAM Power Fail - running state possible tokins issues

A0401002 = RSX VRAM Power Fail - running state possible tokins issues

A0401301 = BE PLL Unlock

A0402120 = HDMI Error (IC2502)

A0403034, A0404402,A0404411 (RSX) = Poor BGA solder connections for RSX need reflow or reball ( you will see errors like - [POWERSEQ] Error : BitTraining RSX:RRAC:RX0:GLOBAL1:RX_STATUS )

A0403034, A0404401 (CELL) = Poor BGA solder connections for CELL need reflow or reball ( you will see errors like - [POWERSEQ] Error : BitTraining BE:RRAC:RX0:GLOBAL1:RX_STATUS )
(With the above errors you will get other errors with the BitTraining they are all related to the poor BGA connection or broken traces under the chips)

A0404002 = RSX_SPI DI/DO ERROR (Poor BGA connection for RSX can cause this error or DEAD RSX)

A0404411 = ERROR ON RSX SPI?

A0801001 = CELL Power on VRAM failure (Potential NEC tokins issue and VCC)

A0801002 = RSX Power on VRAM failure (Potential NEC tokins issue and VCC)

A0801200 = CELL overheating - poor thermal paste or no heatsink attached, GLOD symptoms

A0821200 = HDMI Power on failure (IC2502) - Sil9132CBU chip failure or related power line failure - check diodes,fuses and regulator IC2501

A0902203 = SB GLOD issues, system update to repair nand/nor hashes

A0093003 = CELL_POW_FAIL poweroff state (Potential NEC tokins issue and VCC or Dead/Short in the CELL)

A0093004 = RSX_POW_FAIL poweroff state (Potential NEC tokins issue and VCC or Dead/Short in the RSX (core reads 0.2 ohms))

## Notes on error codes

A0093003 and A0093004 (usually associate with nec tokin faults) have found to have issues with shorts on the PCB layer - COKxx boards seems to have a defect of the pcb layers (too much heating stresses the pcb layers) shorting on the VDD line to the Buck controllers (5v)
which causes leaking voltage.

Sometimes an error code can have an associate error code with it as seen with A0403034 (data error) and RS:RRAC:BX0:BX:FLEXIO_ID Bittraining errors = CELL cant talk or understand the RSX ID code (seen in swapping an 90nm to 65nm or 40nm)


## More in depth SYSCON Error codes meaning
[PS3Dev Wiki Syscon Error Codes](https://www.psdevwiki.com/ps3/Syscon_Error_Codes)
