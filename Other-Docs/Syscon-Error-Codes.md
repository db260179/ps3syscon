# Syscon error codes (errlog)

Reference for the error codes recorded in the syscon error log, as read
with `ERRLOG GET` (external / SW mode) or `errlog` / `lasterrlog`
(internal / CXR mode).

## Code structure

- **A** = fixed value
- **00–7F** = step number of the power-on sequence
- **80** = power-on state
- **90** = power-off state
- **A0** = power on immediately after syscon reset

## Categories

| Category | Meaning |
|----------|---------|
| 1 | System error |
| 2 | Fatal error |
| 3 | Fatal booting error |
| 4 | Data error |

## Recorded errors

| Code | Meaning |
|------|---------|
| A0022110 | MK I2C error (or other clock errors) |
| A0A02031 | Thermal monitor DI/DO not communicating to RSX (possible dead diodes in RSX) |
| A0201B02 | RSX VRAM fail — faulty VRAMs; borked RSX VRAM, VDDIO reading on RSX is infinite = dead RSX |
| A0201B01 | CELL — low resistance on VDDIO (reading should be in megaohms); resistance readings near the tokins read higher than 4.5 Ω = dead core on the CELL |
| A0203010 | BE_INIT or BE_POWGOOD or clock errors |
| A0213011 | BE_SPI CS error |
| A0213013 | BE_SPI DI/DO error — CELL not communicating to syscon via SPI (1.2V MC2_VDDIO and 1.2V BE_VCS no output) = possible shorts on the line, check C4001 and trailing caps. Possible CELL dead? |
| A0232102 | IC6301 possibly faulty — check other DC converters, caps etc in that power line from the schematics |
| A0003001 | POW_FAIL |
| A0302203 | SB_SPI DI/DO error |
| A0313032 | SB_CLOCK or init error (can be related to the CELL solder balls not making proper connection and will most likely have had previous errors like A0403034, A0404401) — check for voltages first! |
| A0401001 | BE VRAM power fail — running state, possible tokins issues |
| A0401002 | RSX VRAM power fail — running state, possible tokins issues |
| A0401301 | BE PLL unlock |
| A0402120 | HDMI error (IC2502) |
| A0403034, A0404402, A0404411 (RSX) | Poor BGA solder connections for RSX, need reflow or reball (you will see errors like `[POWERSEQ] Error : BitTraining RSX:RRAC:RX0:GLOBAL1:RX_STATUS`) |
| A0403034, A0404401 (CELL) | Poor BGA solder connections for CELL, need reflow or reball (you will see errors like `[POWERSEQ] Error : BitTraining BE:RRAC:RX0:GLOBAL1:RX_STATUS`) |

With the BGA errors above you will also get other BitTraining errors — they
are all related to the poor BGA connection or broken traces under the chips.

| Code | Meaning |
|------|---------|
| A0404002 | RSX_SPI DI/DO error (poor BGA connection for RSX can cause this error, or dead RSX) |
| A0404411 | Error on RSX SPI? |
| A0801001 | CELL power-on VRAM failure (potential NEC tokins issue and VCC) |
| A0801002 | RSX power-on VRAM failure (potential NEC tokins issue and VCC) |
| A0801200 | CELL overheating — poor thermal paste or no heatsink attached, GLOD symptoms |
| A0821200 | HDMI power-on failure (IC2502) — Sil9132CBU chip failure or related power line failure — check diodes, fuses and regulator IC2501 |
| A0902203 | SB GLOD issues, system update to repair nand/nor hashes |
| A0093003 | CELL_POW_FAIL power-off state (potential NEC tokins issue and VCC, or dead/short in the CELL) |
| A0093004 | RSX_POW_FAIL power-off state (potential NEC tokins issue and VCC, or dead/short in the RSX — core reads 0.2 Ω) |

## Notes on error codes

- A0093003 and A0093004 (usually associated with NEC tokin faults) have
  been found to have issues with shorts on the PCB layer — COKxx boards
  seem to have a defect of the PCB layers (too much heating stresses the
  PCB layers) shorting on the VDD line to the buck controllers (5V),
  which causes leaking voltage.
- Sometimes an error code can have an associated error code with it, as
  seen with A0403034 (data error) and
  `RS:RRAC:BX0:BX:FLEXIO_ID` BitTraining errors = CELL can't talk to or
  understand the RSX ID code (seen when swapping a 90nm for a 65nm or 40nm).

## More in depth

[PS3Dev Wiki Syscon Error Codes](https://www.psdevwiki.com/ps3/Syscon_Error_Codes)
