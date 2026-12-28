#!/usr/bin/env python3
"""PS3 syscon GUI — send syscon commands over a 3.3 V USB-TTL serial adapter.

Install:  pip install pyserial pycryptodomex
Run:      python ps3_syscon_gui.py

Protocol and auth logic adapted from ps3_syscon_uart_script.py in
https://github.com/db260179/ps3syscon
"""
import json
import os
import re
import threading
import time
import tkinter as tk
from dataclasses import dataclass
from tkinter import filedialog, messagebox, scrolledtext, ttk

import serial
from serial.tools import list_ports
from Cryptodome.Cipher import AES

BAUD = {"CXR": 57600, "SW": 57600, "CXRF": 115200}

SC2TB = bytes.fromhex("71f03f184c01c5ebc3f6a22a42ba9525")
TB2SC = bytes.fromhex("907e730f4d4e0a0b7b75f030eb1d9d36")
VALUE = bytes.fromhex("3350BD7820345C29056A223BA220B323")
ZERO = bytes(16)
AUTH1R_HEADER = bytes.fromhex("10100000FFFFFFFF0000000000000000")
AUTH2_HEADER = bytes.fromhex("10010000000000000000000000000000")
AUTH1_BODY = "10" + "0" * 126

CONFIG_DIR = os.path.join(os.path.expanduser("~"), ".config", "ps3syscon")


# --------------------------------------------------------------------------
# Command tables, from db260179/ps3syscon (PS3-Uart-Guide-V2).
# A trailing space in the command text means "needs arguments": the button
# fills the input box instead of sending.
# --------------------------------------------------------------------------

@dataclass(frozen=True)
class Command:
    text: str
    hint: str

    @property
    def needs_args(self):
        return self.text.endswith(" ")

    @property
    def label(self):
        return self.text.strip() + ("…" if self.needs_args else "")


def _cmds(pairs):
    return [Command(*p.split("|", 1)) for p in pairs]


EXTERNAL = {
    "Status / errors": _cmds([
        "VER|Syscon version", "ERRLOG GET 00|Read error log entry (00-1F)",
        "ERRLOG GET |ERRLOG GET [index]", "ERRLOG START|Start error logging",
        "ERRLOG STOP|Stop error logging", "ERRLOG CLEAR|Erase the error log",
        "CID GET|CID", "ECID GET|ECID", "VID GET|VID", "REV SB|Southbridge revision",
        "SPU INFO|SPU info", "KSV|KSV", "PORTSTAT|Port status", "AUTHVER GET|Read auth version",
        "AUTHVER SET |AUTHVER SET [value]"]),
    "Power": _cmds([
        "BOOT MODE |BOOT MODE [args]", "BOOT CONT|Continue boot", "BOOTENABLE |BOOTENABLE [args]",
        "SHUTDOWN|Shut down", "HALT|Halt syscon", "BUZ |BUZ [args] - buzzer"]),
    "Fans": _cmds([
        "FAN GETPOLICY |FAN GETPOLICY [args]", "FAN SETPOLICY |FAN SETPOLICY [args]",
        "FAN GETDUTY |FAN GETDUTY [args]", "FAN SETDUTY |FAN SETDUTY [args]",
        "FAN START|Start fan control", "FAN STOP|Stop fan control", "SERVFAN |SERVFAN [args]"]),
    "Memory / EEPROM": _cmds([
        "EEP GET 3961 01|Read internal-mode flag", "EEP GET |EEP GET [offset] [length]",
        "EEP SET |EEP SET [offset] [length] [value]", "EEP INIT|Initialise EEPROM",
        "PDAREA GET |PDAREA GET [args]", "PDAREA SET |PDAREA SET [args]",
        "CSAREA GET |CSAREA GET [args]", "CSAREA SET |CSAREA SET [args]",
        "R8 |R8 [address]", "R16 |R16 [address]", "R32 |R32 [address]",
        "W8 |W8 [address] [value]", "W16 |W16 [address] [value]", "W32 |W32 [address] [value]",
        "RBE |RBE [address] - read BE", "WBE |WBE [address] [value] - write BE"]),
}

INTERNAL = {
    "Status / errors": _cmds([
        "help|Syscon help screen",
        "errlog|Full error log", "lasterrlog|Last error since boot", "geterrlog |geterrlog [id]",
        "disp_err|Display errors", "clear_err |clear_err last/eeprom/all", "clearerrlog|Clear error log",
        "becount|Bringup/shutdown count and power-on time", "bestat|BE status", "version|Firmware version",
        "revision|Soft ID", "hversion|Platform ID", "bsn|Board serial number", "boardconfig|Board configuration",
        "powerstate|Power state", "powupcause|Power-up cause", "bstatus|HDMI-related status",
        "getrtc|Read clock", "csum|Firmware checksum", "poll|Poll log", "task|List tasks",
        "trace |trace [args] (use help)", "startlogerrtsk|Start error log task",
        "stoplogerrtsk|Stop error log task", "restartlogerrtoeep|Resume error logging to EEPROM",
        "stoplogerrtoeep|Stop error logging to EEPROM"]),
    "Power": _cmds([
        "bringup|Turn PS3 on", "shutdown|Turn PS3 off", "powersw|Power switch", "resetsw|Reset switch",
        "ejectsw|Eject switch", "halt|Halt syscon", "syspowdown |syspowdown 0 0 0", "bepgoff|BE power grid off",
        "powbtnmode |powbtnmode [0/1]", "buzz |buzz [freq]", "buzzpattern |buzzpattern [freq] [pattern] [count]",
        "bootbeep stat|Boot beep state", "bootbeep |bootbeep on/off", "ledmode |ledmode [id] [id]"]),
    "Fans / thermal": _cmds([
        "tmp |tmp [zone] - temperature", "tsensor |tsensor [sensor] - raw temperature", "tzone|Thermal zones",
        "duty |duty get/set... - fan duty", "fantbl |fantbl get/set/gettable/settable...",
        "fanconpolicy |fanconpolicy get/set/getini/setini", "fanconmode get|Fan control mode",
        "trp |trp get/set/getini/setini", "hyst |hyst get/set/getini/setini",
        "tshutdown |tshutdown get/set/getini/setini", "tshutdowntime |tshutdowntime [time]",
        "thermfatalmode |thermfatalmode canboot/cannotboot", "therrclr|Clear thermal register",
        "ltstest |ltstest get/set be/rsx", "fandiag|Fan test", "thrm|Listed as doing nothing",
        "fancon|Listed as doing nothing", "fanconautotype|Listed as doing nothing",
        "faninictrl|Listed as doing nothing", "fanpol|Listed as doing nothing",
        "fanservo|Listed as doing nothing", "thalttest|Listed as doing nothing"]),
    "Memory / EEPROM": _cmds([
        "eepcsum|EEPROM checksum state", "eepromcheck |eepromcheck [id]", "eeprominit |eeprominit [id]",
        "r |r [offset] [length]", "r16 |r16 [offset] [length]", "r32 |r32 [offset] [length]",
        "r64 |r64 [offset] [length]", "r64d |r64d [offset] [length]", "w |w [offset] [value]",
        "w16 |w16 [offset] [value]", "w32 |w32 [offset] [value]", "w64 |w64 [offset] [value]",
        "rbe |rbe [offset] - read BE", "wbe |wbe [offset] [value] - write BE",
        "rrsxc |rrsxc [offset] [length] - read RSX", "wrsxc |wrsxc [offset] [value] - write RSX",
        "patchcsum|Patch checksum", "patchvereep|Patch version (EEPROM)", "patchverram|Patch version (RAM)",
        "printpatch|Print patch", "firmud|Firmware update"]),
    "Diagnostics / other": _cmds([
        "diag |diag (send with no args for help)", "hdmi |hdmi (use help)", "hdmiid|HDMI IDs", "hdmiid2|HDMI IDs",
        "dve |dve help/set/save/show", "xdrdiag |xdrdiag start/info/result", "xiodiag|XIO diagnostics",
        "devpm |devpm ata/pci/pciex/rsx", "portscan |portscan [port]", "comm|Communication mode",
        "commt |commt help/start/stop/send", "cp |cp ready/busy/reset/beepremote...",
        "bepkt |bepkt show/set/unset/mode/debug/help", "printmode |printmode [0-3]", "LS|LabStation mode",
        "osbo|Unknown; sets 0x2000F60", "wmmto get|Watchdog timeout", "send |send [args]", "recv|Receive",
        "xrcv|Xmodem receive", "rtcreset|Reset clock", "scopen|Auth related", "scclose|Auth related",
        "scasv2|Auth related", "scagv2|Auth related"]),
}

# Commands that write, erase, stop something important or have unclear effects.
RISKY = {"w", "w8", "w16", "w32", "w64", "wbe", "wrsxc", "eeprominit", "firmud", "clearerrlog",
         "clear_err", "rtcreset", "halt", "osbo", "syspowdown", "send", "stoplogerrtoeep",
         "stoplogerrtsk", "thermfatalmode", "therrclr", "tshutdowntime", "bepgoff", "powbtnmode",
         "shutdown", "boot", "bootenable", "servfan"}

# "Scan" sends only these. It is an allow-list of reads and help screens;
# serial numbers and console IDs are left out so the report can be shared.
SCAN_EXTERNAL = (
    ["VER"] + [f"ERRLOG GET {i:02X}" for i in range(32)] +
    ["REV SB", "SPU INFO", "PORTSTAT", "AUTHVER GET", "EEP GET 3961 01"])

SCAN_INTERNAL = [
    "version", "revision", "hversion", "boardconfig", "errlog", "lasterrlog", "disp_err",
    "becount", "bestat", "powerstate", "powupcause", "bstatus", "getrtc", "csum", "eepcsum",
    "patchcsum", "patchvereep", "patchverram", "tzone", "tmp 0", "tsensor 0", "duty get",
    "fantbl getini", "fanconmode get", "fanconpolicy get", "trp get", "hyst get",
    "tshutdown get", "bootbeep stat", "wmmto get", "r 3900 100",
    "diag", "hdmi help", "dve help", "commt help", "bepkt help", "trace help"]


def is_risky(cmd):
    words = cmd.lower().split()
    return words[0] in RISKY or any(
        w.startswith("set") or w in ("init", "clear", "stop", "unset", "save") for w in words[1:])


def csum(text):
    return "{:02X}".format(sum(text.encode("ascii")) & 0xFF)


def load_settings():
    try:
        with open(os.path.join(CONFIG_DIR, "gui.json"), encoding="utf-8") as f:
            return json.load(f)
    except (OSError, ValueError):
        return {}


def save_settings(settings):
    try:
        os.makedirs(CONFIG_DIR, exist_ok=True)
        with open(os.path.join(CONFIG_DIR, "gui.json"), "w", encoding="utf-8") as f:
            json.dump(settings, f)
    except OSError:
        pass


# --------------------------------------------------------------------------
# Protocol
# --------------------------------------------------------------------------

class Syscon:
    """One open serial connection to a syscon."""

    def __init__(self, port, mode):
        self.mode = mode
        self.ser = serial.Serial(port, BAUD[mode], timeout=0.1)

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        self.close()

    def close(self):
        if self.ser is not None and self.ser.is_open:
            self.ser.close()
        self.ser = None

    def _read_reply(self, timeout=5.0, quiet=0.5):
        """Read until the line has been silent for `quiet` seconds."""
        data, start = b"", time.time()
        last = start
        while time.time() - start < timeout:
            chunk = self.ser.read(self.ser.in_waiting or 1)
            if chunk:
                data += chunk
                last = time.time()
            elif data and time.time() - last >= quiet:
                break
        return data.decode("ascii", "ignore").strip()

    def send(self, cmd, timeout=5.0):
        """Send one command, return the syscon's reply as text."""
        if self.ser is None:
            raise RuntimeError("not connected")
        self.ser.reset_input_buffer()
        if self.mode == "CXR":
            packet = f"C:{csum(cmd)}:{cmd}"
            head = len("C:00:") + 10
            # long commands go out in small chunks
            chunks = [packet[:head]] + [packet[i:i + 15] for i in range(head, len(packet), 15)]
            chunks[-1] += "\r\n"
            for chunk in chunks:
                self.ser.write(chunk.encode("ascii"))
        elif self.mode == "SW":
            if len(cmd) >= 0x40:
                self.send("SETCMDLONG FF FF", timeout=timeout)
                self.ser.reset_input_buffer()
            self.ser.write(f"{cmd}:{csum(cmd)}\r\n".encode("ascii"))
        else:  # CXRF
            self.ser.write((cmd + "\r\n").encode("ascii"))
        self.ser.flush()
        return self._decode(self._read_reply(timeout=timeout))

    def _decode(self, reply):
        """Strip framing and verify checksums. CXRF is plain text."""
        if not reply:
            return "(no reply - check wiring, mode, and that the PS3 has standby power)"
        if self.mode == "CXR":
            parts = reply.split(":", 2)
            if len(parts) == 3 and parts[0] in ("R", "E") and parts[1] == csum(parts[2]):
                return parts[2]
        elif self.mode == "SW":
            lines = [line.rstrip("\r").rsplit(":", 1) for line in reply.split("\n")]
            if all(len(p) == 2 and p[1] in (csum(p[0]), csum(p[0] + "\n")) for p in lines):
                return "\n".join(p[0] for p in lines)
        else:
            return reply
        return "(bad frame or checksum) " + reply

    def auth(self):
        if self.mode == "CXRF":
            if "SC_READY" not in self.send("scopen"):
                return "Auth failed: no SC_READY from scopen"
            reply = self.send(AUTH1_BODY)
        else:
            reply = self.send("AUTH1 " + AUTH1_BODY)

        match = re.search(AUTH1R_HEADER.hex() + "[0-9a-f]{96}", reply, re.I)
        if not match:
            return "Auth failed: unexpected AUTH1 reply:\n" + reply
        body = bytes.fromhex(match.group())[0x10:]
        data = AES.new(SC2TB, AES.MODE_CBC, ZERO).decrypt(body)
        if data[0x8:0x10] != ZERO[:8] or data[0x10:0x20] != VALUE or data[0x20:0x30] != ZERO:
            return "Auth failed: AUTH1 reply did not decrypt correctly"
        new = data[0x8:0x10] + data[0x0:0x8] + ZERO + ZERO
        auth2 = (AUTH2_HEADER + AES.new(TB2SC, AES.MODE_CBC, ZERO).encrypt(new)).hex().upper()

        if self.mode == "CXRF":
            reply = self.send(auth2)
            ok = "SC_SUCCESS" in reply
        else:
            reply = self.send("AUTH2 " + auth2)
            ok = reply.split()[:2] == ["OK", "00000000"]
        return "Auth successful" if ok else "Auth failed:\n" + reply


# --------------------------------------------------------------------------
# Theme
# --------------------------------------------------------------------------

THEME = {
    "bg": "#1e2026", "panel": "#262932", "panel_hi": "#333743",
    "fg": "#d7d9de", "dim": "#8b91a0",
    "accent": "#4d9fff", "danger": "#ff6b6b", "ok": "#56d364", "err": "#ffa198",
    "console_bg": "#14161a", "console_fg": "#c9cdd6", "cmd_fg": "#79c0ff",
    "field": "#1a1c22", "sel": "#2f4d7a",
}

HELP = "… fills the input box — add arguments, then Enter.   Red buttons ask before sending."


def apply_theme(root):
    t = THEME
    style = ttk.Style(root)
    style.theme_use("clam")
    style.configure(".", background=t["bg"], foreground=t["fg"],
                    bordercolor=t["panel"], darkcolor=t["panel"], lightcolor=t["bg"])
    style.configure("TFrame", background=t["bg"])
    style.configure("Panel.TFrame", background=t["panel"])
    style.configure("TLabel", background=t["bg"], foreground=t["fg"])
    style.configure("Panel.TLabel", background=t["panel"], foreground=t["fg"])
    style.configure("Dim.TLabel", background=t["bg"], foreground=t["dim"])
    style.configure("DimPanel.TLabel", background=t["panel"], foreground=t["dim"])
    style.configure("TButton", background=t["panel"], foreground=t["fg"],
                    borderwidth=1, focusthickness=0, padding=(8, 4))
    style.map("TButton",
              background=[("active", t["panel_hi"]), ("disabled", t["bg"])],
              foreground=[("disabled", t["dim"])])
    style.configure("Connect.TButton", background="#1f4d7a", foreground="white")
    style.map("Connect.TButton",
              background=[("active", "#2a6399"), ("disabled", t["panel"])],
              foreground=[("disabled", t["dim"])])
    style.configure("Danger.TButton", foreground=t["danger"])
    style.map("Danger.TButton",
              foreground=[("active", t["danger"]), ("disabled", t["dim"])])
    style.configure("TNotebook", background=t["bg"], borderwidth=0)
    style.configure("TNotebook.Tab", background=t["bg"], foreground=t["dim"],
                    padding=(12, 4), borderwidth=1)
    style.map("TNotebook.Tab",
              background=[("selected", t["panel"])],
              foreground=[("selected", t["fg"])])
    style.configure("TEntry", fieldbackground=t["field"], foreground=t["fg"],
                    insertcolor=t["fg"], bordercolor=t["panel"], lightcolor=t["field"])
    style.configure("TCombobox", fieldbackground=t["field"], background=t["panel"],
                    foreground=t["fg"], arrowcolor=t["fg"], bordercolor=t["panel"])
    style.map("TCombobox",
              fieldbackground=[("readonly", t["field"])],
              foreground=[("readonly", t["fg"])])
    style.configure("TPanedWindow", background=t["bg"])
    style.configure("TScrollbar", background=t["panel"], troughcolor=t["bg"],
                    arrowcolor=t["dim"], bordercolor=t["bg"])
    style.map("TScrollbar", background=[("active", t["panel_hi"])])
    root.configure(bg=t["bg"])
    root.option_add("*TCombobox*Listbox.background", t["field"])
    root.option_add("*TCombobox*Listbox.foreground", t["fg"])
    root.option_add("*TCombobox*Listbox.selectBackground", t["sel"])
    root.option_add("*TCombobox*Listbox.selectForeground", t["fg"])


class Tooltip:
    """Hover tooltip — tkinter has no built-in one."""

    DELAY = 450

    def __init__(self, widget, text):
        self.widget, self.text, self.tip, self.job = widget, text, None, None
        widget.bind("<Enter>", self._schedule, add="+")
        widget.bind("<Leave>", self._hide, add="+")
        widget.bind("<ButtonPress>", self._hide, add="+")

    def _schedule(self, _event=None):
        self._hide()
        self.job = self.widget.after(self.DELAY, self._show)

    def _show(self):
        self.job = None
        self.tip = tk.Toplevel(self.widget)
        self.tip.wm_overrideredirect(True)
        self.tip.wm_geometry(f"+{self.widget.winfo_rootx() + 14}"
                             f"+{self.widget.winfo_rooty() + self.widget.winfo_height() + 4}")
        label = tk.Label(self.tip, text=self.text, justify="left", wraplength=340,
                         background="#2b2f38", foreground=THEME["fg"],
                         relief="solid", borderwidth=1, padx=8, pady=4,
                         font=("TkDefaultFont", 9))
        label.pack()

    def _hide(self, _event=None):
        if self.job:
            self.widget.after_cancel(self.job)
            self.job = None
        if self.tip:
            self.tip.destroy()
            self.tip = None


# --------------------------------------------------------------------------
# App
# --------------------------------------------------------------------------

class App:
    def __init__(self, root):
        self.root = root
        self.sc = None
        self.busy = False
        self.scanning = self.stop_scan = self.authed = False
        self.scan_status = ""
        self.history, self.pos = [], 0
        self.port_labels = {}          # display label -> device path
        self.settings = load_settings()

        root.title("PS3 Syscon")
        root.minsize(920, 560)
        root.geometry(self.settings.get("geometry", "1120x660"))
        root.protocol("WM_DELETE_WINDOW", self.on_close)

        self.build_topbar()
        self.build_body()
        self.build_statusbar()
        self.refresh()
        self.update_state()

    # ------------------------------------------------------------- layout --

    def build_topbar(self):
        top = ttk.Frame(self.root, padding=(8, 6))
        top.pack(side="top", fill="x")

        ttk.Label(top, text="Port").pack(side="left")
        self.port = ttk.Combobox(top, width=30)
        self.port.pack(side="left", padx=(4, 2))
        ttk.Button(top, text="Refresh", command=self.refresh).pack(side="left")

        ttk.Label(top, text="Mode").pack(side="left", padx=(14, 4))
        self.mode = ttk.Combobox(top, values=list(BAUD), width=6, state="readonly")
        self.mode.set(self.settings.get("mode", "CXR"))
        self.mode.pack(side="left")

        self.connect_btn = ttk.Button(top, text="Connect", style="Connect.TButton",
                                      command=self.toggle)
        self.connect_btn.pack(side="left", padx=(14, 4))
        self.auth_btn = ttk.Button(top, text="Auth", command=self.do_auth, state="disabled")
        self.auth_btn.pack(side="left")
        self.scan_btn = ttk.Button(top, text="Scan", command=self.scan, state="disabled")
        self.scan_btn.pack(side="left", padx=4)

    def build_body(self):
        pane = ttk.PanedWindow(self.root, orient="horizontal")
        pane.pack(fill="both", expand=True, padx=6, pady=(0, 4))

        console = ttk.Frame(pane)
        pane.add(console, weight=3)

        inputrow = ttk.Frame(console)
        inputrow.pack(side="bottom", fill="x")
        self.entry = ttk.Entry(inputrow, font=("TkFixedFont", 10))
        self.entry.pack(side="left", fill="x", expand=True, padx=(0, 4))
        self.entry.bind("<Return>", lambda e: self.do_send())
        self.entry.bind("<Up>", lambda e: self.recall(-1))
        self.entry.bind("<Down>", lambda e: self.recall(1))
        self.send_btn = ttk.Button(inputrow, text="Send", command=self.do_send, state="disabled")
        self.send_btn.pack(side="left")
        ttk.Button(inputrow, text="Clear", command=self.clear_log).pack(side="left", padx=4)
        ttk.Button(inputrow, text="Save log", command=self.save_log).pack(side="left")

        self.log = scrolledtext.ScrolledText(
            console, font=("TkFixedFont", 10), state="disabled", wrap="word",
            background=THEME["console_bg"], foreground=THEME["console_fg"],
            insertbackground=THEME["fg"], relief="flat", padx=8, pady=6)
        self.log.tag_configure("cmd", foreground=THEME["cmd_fg"])
        self.log.tag_configure("err", foreground=THEME["err"])
        self.log.tag_configure("ok", foreground=THEME["ok"])
        self.log.tag_configure("sys", foreground=THEME["dim"])
        self.log.pack(fill="both", expand=True)

        panel = ttk.Frame(pane, style="Panel.TFrame")
        pane.add(panel, weight=1)

        head = ttk.Frame(panel, padding=(8, 6, 8, 0))
        head.pack(fill="x")
        ttk.Label(head, text="Commands", style="Panel.TLabel",
                  font=("TkDefaultFont", 11, "bold")).pack(side="left")
        self.filter = ttk.Entry(head)
        self.filter.pack(side="right", fill="x", expand=True, padx=(10, 0))
        self.filter.insert(0, self.settings.get("filter", ""))
        self.filter.bind("<KeyRelease>", lambda e: self.filter_commands())
        self.filter.bind("<Escape>", lambda e: self.filter.delete(0, "end") or self.filter_commands())

        ttk.Label(panel, style="DimPanel.TLabel", wraplength=380, justify="left",
                  text=HELP).pack(fill="x", padx=8, pady=(0, 4))

        self.tabs = ttk.Notebook(panel)
        self.tabs.pack(fill="both", expand=True, padx=8, pady=(0, 8))
        self.tab_groups = {0: [], 1: []}
        for idx, (title, groups) in enumerate((("External (CXR)", EXTERNAL),
                                               ("Internal (CXRF / SW)", INTERNAL))):
            self.build_tab(idx, title, groups)
        self.mode.bind("<<ComboboxSelected>>", lambda e: self.select_tab())

        self.root.update_idletasks()
        pane.sashpos(0, 420)

    def build_tab(self, idx, title, groups):
        page = ttk.Frame(self.tabs)
        self.tabs.add(page, text=title)
        canvas = tk.Canvas(page, highlightthickness=0, bd=0, background=THEME["panel"])
        bar = ttk.Scrollbar(page, orient="vertical", command=canvas.yview)
        canvas.configure(yscrollcommand=bar.set)
        bar.pack(side="right", fill="y")
        canvas.pack(side="left", fill="both", expand=True)
        inner = ttk.Frame(canvas, style="Panel.TFrame")
        win = canvas.create_window(0, 0, window=inner, anchor="nw")
        inner.bind("<Configure>", lambda e: canvas.configure(scrollregion=canvas.bbox("all")))
        canvas.bind("<Configure>", lambda e: canvas.itemconfigure(win, width=e.width))
        inner.columnconfigure(0, weight=1, uniform="cmd")
        inner.columnconfigure(1, weight=1, uniform="cmd")
        row = 0
        for name, cmds in groups.items():
            header = ttk.Label(inner, text=name, style="Panel.TLabel",
                               font=("TkDefaultFont", 10, "bold"))
            header.grid(row=row, column=0, columnspan=2, sticky="w", pady=(10, 2))
            row += 1
            items = []
            for i, cmd in enumerate(cmds):
                button = self.command_button(inner, cmd)
                button.grid(row=row + i // 2, column=i % 2, sticky="ew", padx=1, pady=1)
                items.append((button, f"{cmd.text} {cmd.hint}".lower()))
            row += (len(cmds) + 1) // 2
            self.tab_groups[idx].append((header, items))
        self.bind_wheel(canvas, canvas)

    def command_button(self, parent, cmd):
        style = "Danger.TButton" if is_risky(cmd.text) else "TButton"
        button = ttk.Button(parent, text=cmd.label, style=style,
                            command=lambda: self.click(cmd.text))
        Tooltip(button, cmd.hint)
        return button

    def bind_wheel(self, widget, canvas):
        def scroll(event):
            up = event.num == 4 or event.delta > 0
            canvas.yview_scroll(-3 if up else 3, "units")

        for event in ("<MouseWheel>", "<Button-4>", "<Button-5>"):
            widget.bind(event, scroll)
        for child in widget.winfo_children():
            self.bind_wheel(child, canvas)

    def build_statusbar(self):
        bar = ttk.Frame(self.root, padding=(8, 2))
        bar.pack(side="bottom", fill="x")
        self.state = tk.Label(bar, text="○ Disconnected", fg=THEME["dim"], bg=THEME["bg"])
        self.state.pack(side="left")
        self.hint = tk.Label(bar, text="", fg=THEME["dim"], bg=THEME["bg"])
        self.hint.pack(side="right")

    # ------------------------------------------------------------ helpers --

    def select_tab(self):
        self.tabs.select(0 if self.mode.get() == "CXR" else 1)

    def filter_commands(self):
        needle = self.filter.get().strip().lower()
        for groups in self.tab_groups.values():
            for header, items in groups:
                visible = False
                for button, text in items:
                    if not needle or needle in text:
                        button.grid()
                        visible = True
                    else:
                        button.grid_remove()
                if visible or not needle:
                    header.grid()
                else:
                    header.grid_remove()

    def write(self, text, tag=None):
        self.log.config(state="normal")
        self.log.insert("end", text + "\n", tag)
        self.log.see("end")
        self.log.config(state="disabled")

    def _tag_for(self, line):
        low = line.lower()
        if low.startswith(("error:", "(no reply", "(bad frame", "auth failed", "ng ")):
            return "err"
        if low.startswith(("ok ", "auth successful")) or "sc_success" in low:
            return "ok"
        return None

    def refresh(self):
        self.port_labels = {}
        for p in list_ports.comports():
            label = p.device
            if p.product or p.manufacturer:
                label += f"  —  {p.product or p.manufacturer}"
            self.port_labels[label] = p.device
        self.port["values"] = list(self.port_labels)
        current = self.port.get()
        if current not in self.port_labels:
            saved = self.settings.get("port")
            if saved in self.port_labels.values():
                self.port.set(next(l for l, d in self.port_labels.items() if d == saved))
            elif self.port_labels:
                self.port.set(list(self.port_labels)[-1])

    def update_state(self):
        if self.scanning:
            self.state.config(text=self.scan_status, fg=THEME["accent"])
        elif self.sc:
            text = f"● Connected — {self.sc.mode}"
            if self.authed:
                text += " — Auth OK"
            self.state.config(text=text, fg=THEME["ok"] if self.authed else THEME["accent"])
        else:
            self.state.config(text="○ Disconnected", fg=THEME["dim"])

        ready = self.sc is not None and not self.busy and not self.scanning
        self.send_btn.config(state="normal" if ready else "disabled")
        self.auth_btn.config(state="normal" if ready else "disabled")
        self.scan_btn.config(text="Stop scan" if self.scanning else "Scan",
                             state="normal" if (ready or self.scanning) else "disabled")
        self.connect_btn.config(text="Disconnect" if self.sc else "Connect",
                                state="disabled" if self.busy else "normal")
        self.port.config(state="disabled" if self.sc else "normal")
        self.mode.config(state="disabled" if self.sc else "normal")

    def run(self, func, done=None):
        """Run serial I/O off the UI thread so the window stays responsive."""
        self.busy = True
        self.update_state()
        result = []

        def work():
            try:
                result.append(("ok", func()))
            except Exception as e:
                result.append(("err", f"Error: {e}"))

        thread = threading.Thread(target=work, daemon=True)
        thread.start()

        def poll():
            if thread.is_alive():
                self.root.after(50, poll)
                return
            kind, payload = result[0]
            self.write(payload, "err" if kind == "err" else self._tag_for(payload))
            self.busy = False
            self.update_state()
            if done:
                done(payload)

        poll()

    # ------------------------------------------------------------- actions --

    def toggle(self):
        if self.busy or self.scanning:
            return
        if self.sc:
            self.sc.close()
            self.sc = None
            self.authed = False
            self.write("Disconnected.", "sys")
        else:
            port = self.port_labels.get(self.port.get(), self.port.get()).strip()
            if not port:
                messagebox.showerror("No port", "Pick a serial port first.")
                return
            try:
                self.sc = Syscon(port, self.mode.get())
            except Exception as e:
                messagebox.showerror("Connection failed", str(e))
                return
            self.write(f"Connected to {port} ({self.sc.mode}, {BAUD[self.sc.mode]} baud).", "sys")
        self.update_state()

    def click(self, cmd):
        """Fill the input box; send straight away if no arguments are needed."""
        self.entry.delete(0, "end")
        self.entry.insert(0, cmd)
        self.entry.focus_set()
        if not cmd.endswith(" "):
            self.do_send()

    def do_send(self):
        cmd = self.entry.get().strip()
        if not cmd:
            return
        if not self.sc:
            self.write(f"Not connected — '{cmd}' was not sent.", "sys")
            return
        if self.busy or self.scanning:
            return
        if is_risky(cmd) and not messagebox.askyesno(
                "Confirm command",
                "This command can change or erase syscon data, or affect power or cooling.\n\nSend:\n"
                + cmd):
            return
        self.history.append(cmd)
        self.pos = len(self.history)
        self.entry.delete(0, "end")
        self.write("> " + cmd, "cmd")
        self.run(lambda: self.sc.send(cmd))

    def do_auth(self):
        if not self.sc or self.busy or self.scanning:
            return
        self.write("> auth", "cmd")

        def done(reply):
            self.authed = reply == "Auth successful"
            self.update_state()

        self.run(self.sc.auth, done=done)

    def scan(self):
        """Send every read-only command for this mode, then save the replies."""
        if self.scanning:
            self.stop_scan = True
            return
        if self.busy or not self.sc:
            return
        commands = SCAN_EXTERNAL if self.sc.mode == "CXR" else SCAN_INTERNAL
        if not messagebox.askokcancel(
                "Scan",
                f"Send {len(commands)} read-only commands? "
                + ("" if self.authed else
                   "\n\nYou have not authenticated, so many may be refused. Cancel and click Auth first.")):
            return
        self.scanning, self.stop_scan = True, False
        report = [f"PS3 syscon scan — mode {self.sc.mode}, "
                  f"authenticated: {'yes' if self.authed else 'no'}",
                  f"Date: {time.strftime('%Y-%m-%d %H:%M:%S')}"]
        queue_ = list(commands)
        sent = 0

        def step():
            nonlocal sent
            if self.stop_scan or not queue_:
                self.finish_scan(report, len(queue_))
                return
            cmd = queue_.pop(0)
            sent += 1
            self.scan_status = f"Scanning {sent}/{len(commands)} — {cmd}"
            self.update_state()
            self.write("> " + cmd, "cmd")

            def done(reply):
                report.append(f"> {cmd}\n{reply}")
                # nothing back from the very first command: the link is down
                if sent == 1 and reply.startswith(("(no reply", "Error:")):
                    self.stop_scan = True
                step()

            self.run(lambda: self.sc.send(cmd), done=done)

        step()

    def finish_scan(self, report, remaining):
        self.scanning = False
        self.scan_status = ""
        self.update_state()
        if remaining:
            report.append(f"(scan stopped early, {remaining} commands not sent)")
        text = "\n".join(report) + "\n"
        path = filedialog.asksaveasfilename(
            title="Save scan results", defaultextension=".txt",
            initialfile="syscon_scan.txt", filetypes=[("Text", "*.txt")])
        if not path:
            self.write("Scan not saved — the results are in the console; use Save log.", "sys")
            return
        try:
            with open(path, "w", encoding="utf-8") as f:
                f.write(text)
            self.write(f"Scan saved to {path}", "ok")
        except OSError as e:
            messagebox.showerror("Could not save", str(e))

    def save_log(self):
        path = filedialog.asksaveasfilename(
            title="Save console log", defaultextension=".txt",
            initialfile="syscon_log.txt", filetypes=[("Text", "*.txt")])
        if not path:
            return
        try:
            with open(path, "w", encoding="utf-8") as f:
                f.write(self.log.get("1.0", "end"))
            self.write(f"Log saved to {path}", "sys")
        except OSError as e:
            messagebox.showerror("Could not save", str(e))

    def clear_log(self):
        self.log.config(state="normal")
        self.log.delete("1.0", "end")
        self.log.config(state="disabled")

    def recall(self, step):
        if self.history:
            self.pos = max(0, min(len(self.history), self.pos + step))
            self.entry.delete(0, "end")
            if self.pos < len(self.history):
                self.entry.insert(0, self.history[self.pos])
        return "break"

    def on_close(self):
        self.settings.update({
            "port": self.port_labels.get(self.port.get(), self.port.get()),
            "mode": self.mode.get(),
            "filter": self.filter.get(),
            "geometry": self.root.geometry(),
        })
        save_settings(self.settings)
        if self.sc:
            self.sc.close()
        self.root.destroy()


if __name__ == "__main__":
    root = tk.Tk()
    apply_theme(root)
    App(root)
    root.mainloop()
