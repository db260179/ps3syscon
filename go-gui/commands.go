package main

import (
	"fmt"
	"strings"
)

// Command is one entry in the command tables. A trailing space in Text
// means "needs arguments": the button fills the input box instead of
// sending, so the user can type the rest.
type Command struct {
	Text string
	Hint string
}

func (c Command) NeedsArgs() bool { return strings.HasSuffix(c.Text, " ") }

// Label is the button text: the command with the trailing space
// replaced by an ellipsis when it needs arguments.
func (c Command) Label() string {
	label := strings.TrimSpace(c.Text)
	if c.NeedsArgs() {
		label += "…"
	}
	return label
}

// commandGroup is one named section of the command panel.
type commandGroup struct {
	Name     string
	Commands []Command
}

// Command tables, from db260179/ps3syscon (PS3-Uart-Guide-V2).
// They mirror the Python GUI (python-gui/v3) exactly.

var externalGroups = []commandGroup{
	{"Status / errors", []Command{
		{"VER", "Syscon version"},
		{"ERRLOG GET 00", "Read error log entry (00-1F)"},
		{"ERRLOG GET ", "ERRLOG GET [index]"},
		{"ERRLOG START", "Start error logging"},
		{"ERRLOG STOP", "Stop error logging"},
		{"ERRLOG CLEAR", "Erase the error log"},
		{"CID GET", "CID"},
		{"ECID GET", "ECID"},
		{"VID GET", "VID"},
		{"REV SB", "Southbridge revision"},
		{"SPU INFO", "SPU info"},
		{"KSV", "KSV"},
		{"PORTSTAT", "Port status"},
		{"AUTHVER GET", "Read auth version"},
		{"AUTHVER SET ", "AUTHVER SET [value]"},
	}},
	{"Power", []Command{
		{"BOOT MODE ", "BOOT MODE [args]"},
		{"BOOT CONT", "Continue boot"},
		{"BOOTENABLE ", "BOOTENABLE [args]"},
		{"SHUTDOWN", "Shut down"},
		{"HALT", "Halt syscon"},
		{"BUZ ", "BUZ [args] - buzzer"},
	}},
	{"Fans", []Command{
		{"FAN GETPOLICY ", "FAN GETPOLICY [args]"},
		{"FAN SETPOLICY ", "FAN SETPOLICY [args]"},
		{"FAN GETDUTY ", "FAN GETDUTY [args]"},
		{"FAN SETDUTY ", "FAN SETDUTY [args]"},
		{"FAN START", "Start fan control"},
		{"FAN STOP", "Stop fan control"},
		{"SERVFAN ", "SERVFAN [args]"},
	}},
	{"Memory / EEPROM", []Command{
		{"EEP GET 3961 01", "Read internal-mode flag"},
		{"EEP GET ", "EEP GET [offset] [length]"},
		{"EEP SET ", "EEP SET [offset] [length] [value]"},
		{"EEP INIT", "Initialise EEPROM"},
		{"PDAREA GET ", "PDAREA GET [args]"},
		{"PDAREA SET ", "PDAREA SET [args]"},
		{"CSAREA GET ", "CSAREA GET [args]"},
		{"CSAREA SET ", "CSAREA SET [args]"},
		{"R8 ", "R8 [address]"},
		{"R16 ", "R16 [address]"},
		{"R32 ", "R32 [address]"},
		{"W8 ", "W8 [address] [value]"},
		{"W16 ", "W16 [address] [value]"},
		{"W32 ", "W32 [address] [value]"},
		{"RBE ", "RBE [address] - read BE"},
		{"WBE ", "WBE [address] [value] - write BE"},
	}},
}

var internalGroups = []commandGroup{
	{"Status / errors", []Command{
		{"help", "Syscon help screen"},
		{"errlog", "Full error log"},
		{"lasterrlog", "Last error since boot"},
		{"geterrlog ", "geterrlog [id]"},
		{"disp_err", "Display errors"},
		{"clear_err ", "clear_err last/eeprom/all"},
		{"clearerrlog", "Clear error log"},
		{"becount", "Bringup/shutdown count and power-on time"},
		{"bestat", "BE status"},
		{"version", "Firmware version"},
		{"revision", "Soft ID"},
		{"hversion", "Platform ID"},
		{"bsn", "Board serial number"},
		{"boardconfig", "Board configuration"},
		{"powerstate", "Power state"},
		{"powupcause", "Power-up cause"},
		{"bstatus", "HDMI-related status"},
		{"getrtc", "Read clock"},
		{"csum", "Firmware checksum"},
		{"poll", "Poll log"},
		{"task", "List tasks"},
		{"trace ", "trace [args] (use help)"},
		{"startlogerrtsk", "Start error log task"},
		{"stoplogerrtsk", "Stop error log task"},
		{"restartlogerrtoeep", "Resume error logging to EEPROM"},
		{"stoplogerrtoeep", "Stop error logging to EEPROM"},
	}},
	{"Power", []Command{
		{"bringup", "Turn PS3 on"},
		{"shutdown", "Turn PS3 off"},
		{"powersw", "Power switch"},
		{"resetsw", "Reset switch"},
		{"ejectsw", "Eject switch"},
		{"halt", "Halt syscon"},
		{"syspowdown ", "syspowdown 0 0 0"},
		{"bepgoff", "BE power grid off"},
		{"powbtnmode ", "powbtnmode [0/1]"},
		{"buzz ", "buzz [freq]"},
		{"buzzpattern ", "buzzpattern [freq] [pattern] [count]"},
		{"bootbeep stat", "Boot beep state"},
		{"bootbeep ", "bootbeep on/off"},
		{"ledmode ", "ledmode [id] [id]"},
	}},
	{"Fans / thermal", []Command{
		{"tmp ", "tmp [zone] - temperature"},
		{"tsensor ", "tsensor [sensor] - raw temperature"},
		{"tzone", "Thermal zones"},
		{"duty ", "duty get/set... - fan duty"},
		{"fantbl ", "fantbl get/set/gettable/settable..."},
		{"fanconpolicy ", "fanconpolicy get/set/getini/setini"},
		{"fanconmode get", "Fan control mode"},
		{"trp ", "trp get/set/getini/setini"},
		{"hyst ", "hyst get/set/getini/setini"},
		{"tshutdown ", "tshutdown get/set/getini/setini"},
		{"tshutdowntime ", "tshutdowntime [time]"},
		{"thermfatalmode ", "thermfatalmode canboot/cannotboot"},
		{"therrclr", "Clear thermal register"},
		{"ltstest ", "ltstest get/set be/rsx"},
		{"fandiag", "Fan test"},
		{"thrm", "Listed as doing nothing"},
		{"fancon", "Listed as doing nothing"},
		{"fanconautotype", "Listed as doing nothing"},
		{"faninictrl", "Listed as doing nothing"},
		{"fanpol", "Listed as doing nothing"},
		{"fanservo", "Listed as doing nothing"},
		{"thalttest", "Listed as doing nothing"},
	}},
	{"Memory / EEPROM", []Command{
		{"eepcsum", "EEPROM checksum state"},
		{"eepromcheck ", "eepromcheck [id]"},
		{"eeprominit ", "eeprominit [id]"},
		{"r ", "r [offset] [length]"},
		{"r16 ", "r16 [offset] [length]"},
		{"r32 ", "r32 [offset] [length]"},
		{"r64 ", "r64 [offset] [length]"},
		{"r64d ", "r64d [offset] [length]"},
		{"w ", "w [offset] [value]"},
		{"w16 ", "w16 [offset] [value]"},
		{"w32 ", "w32 [offset] [value]"},
		{"w64 ", "w64 [offset] [value]"},
		{"rbe ", "rbe [offset] - read BE"},
		{"wbe ", "wbe [offset] [value] - write BE"},
		{"rrsxc ", "rrsxc [offset] [length] - read RSX"},
		{"wrsxc ", "wrsxc [offset] [value] - write RSX"},
		{"patchcsum", "Patch checksum"},
		{"patchvereep", "Patch version (EEPROM)"},
		{"patchverram", "Patch version (RAM)"},
		{"printpatch", "Print patch"},
		{"firmud", "Firmware update"},
	}},
	{"Diagnostics / other", []Command{
		{"diag ", "diag (send with no args for help)"},
		{"hdmi ", "hdmi (use help)"},
		{"hdmiid", "HDMI IDs"},
		{"hdmiid2", "HDMI IDs"},
		{"dve ", "dve help/set/save/show"},
		{"xdrdiag ", "xdrdiag start/info/result"},
		{"xiodiag", "XIO diagnostics"},
		{"devpm ", "devpm ata/pci/pciex/rsx"},
		{"portscan ", "portscan [port]"},
		{"comm", "Communication mode"},
		{"commt ", "commt help/start/stop/send"},
		{"cp ", "cp ready/busy/reset/beepremote..."},
		{"bepkt ", "bepkt show/set/unset/mode/debug/help"},
		{"printmode ", "printmode [0-3]"},
		{"LS", "LabStation mode"},
		{"osbo", "Unknown; sets 0x2000F60"},
		{"wmmto get", "Watchdog timeout"},
		{"send ", "send [args]"},
		{"recv", "Receive"},
		{"xrcv", "Xmodem receive"},
		{"rtcreset", "Reset clock"},
		{"scopen", "Auth related"},
		{"scclose", "Auth related"},
		{"scasv2", "Auth related"},
		{"scagv2", "Auth related"},
	}},
}

// riskyCommands are commands that write, erase, stop something
// important or have unclear effects.
var riskyCommands = map[string]bool{
	"w": true, "w8": true, "w16": true, "w32": true, "w64": true,
	"wbe": true, "wrsxc": true, "eeprominit": true, "firmud": true,
	"clearerrlog": true, "clear_err": true, "rtcreset": true, "halt": true,
	"osbo": true, "syspowdown": true, "send": true, "stoplogerrtoeep": true,
	"stoplogerrtsk": true, "thermfatalmode": true, "therrclr": true,
	"tshutdowntime": true, "bepgoff": true, "powbtnmode": true,
	"shutdown": true, "boot": true, "bootenable": true, "servfan": true,
}

// isRisky reports whether a command should ask for confirmation first.
// The first word is checked against the known-risky set; any following
// word that sets, initialises, clears, stops or saves something also
// makes the command risky.
func isRisky(cmd string) bool {
	words := strings.Fields(strings.ToLower(cmd))
	if len(words) == 0 {
		return false
	}
	if riskyCommands[words[0]] {
		return true
	}
	for _, w := range words[1:] {
		if strings.HasPrefix(w, "set") || w == "init" || w == "clear" ||
			w == "stop" || w == "unset" || w == "save" {
			return true
		}
	}
	return false
}

// Scan lists: commands sent automatically in sequence. They are an
// allow-list of reads and help screens; serial numbers and console IDs
// are left out so the report can be shared.
var scanExternal = func() []string {
	cmds := []string{"VER"}
	for i := 0; i < 32; i++ {
		cmds = append(cmds, fmt.Sprintf("ERRLOG GET %02X", i))
	}
	cmds = append(cmds, "REV SB", "SPU INFO", "PORTSTAT", "AUTHVER GET", "EEP GET 3961 01")
	return cmds
}()

var scanInternal = []string{
	"version", "revision", "hversion", "boardconfig", "errlog", "lasterrlog", "disp_err",
	"becount", "bestat", "powerstate", "powupcause", "bstatus", "getrtc", "csum", "eepcsum",
	"patchcsum", "patchvereep", "patchverram", "tzone", "tmp 0", "tsensor 0", "duty get",
	"fantbl getini", "fanconmode get", "fanconpolicy get", "trp get", "hyst get",
	"tshutdown get", "bootbeep stat", "wmmto get", "r 3900 100",
	"diag", "hdmi help", "dve help", "commt help", "bepkt help", "trace help",
}
