#!/usr/bin/env python3
"""Minimal GUI for sending PS3 syscon commands over a 3.3V USB-TTL serial adapter.

Install:  pip install pyserial pycryptodomex
Run:      python ps3_syscon_gui.py

Protocol and auth logic adapted from ps3_syscon_uart_script.py in
https://github.com/db260179/ps3syscon
"""
import re
import threading
import time
import tkinter as tk
from tkinter import filedialog, messagebox, scrolledtext, ttk

import serial
from serial.tools import list_ports
from Cryptodome.Cipher import AES

HELP = "... = fills the box, add arguments then Enter.   ! = asks before sending."
BAUD = {"CXR": 57600, "SW": 57600, "CXRF": 115200}

SC2TB = bytes.fromhex("71f03f184c01c5ebc3f6a22a42ba9525")
TB2SC = bytes.fromhex("907e730f4d4e0a0b7b75f030eb1d9d36")
VALUE = bytes.fromhex("3350BD7820345C29056A223BA220B323")
ZERO = bytes(16)
AUTH1R_HEADER = bytes.fromhex("10100000FFFFFFFF0000000000000000")
AUTH2_HEADER = bytes.fromhex("10010000000000000000000000000000")
AUTH1_BODY = "10" + "0" * 126

# Buttons, from the command tables in db260179/ps3syscon (PS3-Uart-Guide-V2).
# A trailing space means "needs arguments": the button fills the input box
# instead of sending. Format: "command|hint".
EXTERNAL = {
    "Status / errors": [
        "VER|Syscon version", "ERRLOG GET 00|Read error log entry (00-1F)",
        "ERRLOG GET |ERRLOG GET [index]", "ERRLOG START|Start error logging",
        "ERRLOG STOP|Stop error logging", "ERRLOG CLEAR|Erase the error log",
        "CID GET|CID", "ECID GET|ECID", "VID GET|VID", "REV SB|Southbridge revision",
        "SPU INFO|SPU info", "KSV|KSV", "PORTSTAT|Port status", "AUTHVER GET|Read auth version",
        "AUTHVER SET |AUTHVER SET [value]"],
    "Power": [
        "BOOT MODE |BOOT MODE [args]", "BOOT CONT|Continue boot", "BOOTENABLE |BOOTENABLE [args]",
        "SHUTDOWN|Shut down", "HALT|Halt syscon", "BUZ |BUZ [args] - buzzer"],
    "Fans": [
        "FAN GETPOLICY |FAN GETPOLICY [args]", "FAN SETPOLICY |FAN SETPOLICY [args]",
        "FAN GETDUTY |FAN GETDUTY [args]", "FAN SETDUTY |FAN SETDUTY [args]",
        "FAN START|Start fan control", "FAN STOP|Stop fan control", "SERVFAN |SERVFAN [args]"],
    "Memory / EEPROM": [
        "EEP GET 3961 01|Read internal-mode flag", "EEP GET |EEP GET [offset] [length]",
        "EEP SET |EEP SET [offset] [length] [value]", "EEP INIT|Initialise EEPROM",
        "PDAREA GET |PDAREA GET [args]", "PDAREA SET |PDAREA SET [args]",
        "CSAREA GET |CSAREA GET [args]", "CSAREA SET |CSAREA SET [args]",
        "R8 |R8 [address]", "R16 |R16 [address]", "R32 |R32 [address]",
        "W8 |W8 [address] [value]", "W16 |W16 [address] [value]", "W32 |W32 [address] [value]",
        "RBE |RBE [address] - read BE", "WBE |WBE [address] [value] - write BE"],
}

INTERNAL = {
    "Status / errors": [
        "errlog|Full error log", "lasterrlog|Last error since boot", "geterrlog |geterrlog [id]",
        "disp_err|Display errors", "clear_err |clear_err last/eeprom/all", "clearerrlog|Clear error log",
        "becount|Bringup/shutdown count and power-on time", "bestat|BE status", "version|Firmware version",
        "revision|Soft ID", "hversion|Platform ID", "bsn|Board serial number", "boardconfig|Board configuration",
        "powerstate|Power state", "powupcause|Power-up cause", "bstatus|HDMI-related status",
        "getrtc|Read clock", "csum|Firmware checksum", "poll|Poll log", "task|List tasks",
        "trace |trace [args] (use help)", "startlogerrtsk|Start error log task",
        "stoplogerrtsk|Stop error log task", "restartlogerrtoeep|Resume error logging to EEPROM",
        "stoplogerrtoeep|Stop error logging to EEPROM"],
    "Power": [
        "bringup|Turn PS3 on", "shutdown|Turn PS3 off", "powersw|Power switch", "resetsw|Reset switch",
        "ejectsw|Eject switch", "halt|Halt syscon", "syspowdown |syspowdown 0 0 0", "bepgoff|BE power grid off",
        "powbtnmode |powbtnmode [0/1]", "buzz |buzz [freq]", "buzzpattern |buzzpattern [freq] [pattern] [count]",
        "bootbeep stat|Boot beep state", "bootbeep |bootbeep on/off", "ledmode |ledmode [id] [id]"],
    "Fans / thermal": [
        "tmp |tmp [zone] - temperature", "tsensor |tsensor [sensor] - raw temperature", "tzone|Thermal zones",
        "duty |duty get/set... - fan duty", "fantbl |fantbl get/set/gettable/settable...",
        "fanconpolicy |fanconpolicy get/set/getini/setini", "fanconmode get|Fan control mode",
        "trp |trp get/set/getini/setini", "hyst |hyst get/set/getini/setini",
        "tshutdown |tshutdown get/set/getini/setini", "tshutdowntime |tshutdowntime [time]",
        "thermfatalmode |thermfatalmode canboot/cannotboot", "therrclr|Clear thermal register",
        "ltstest |ltstest get/set be/rsx", "fandiag|Fan test", "thrm|Listed as doing nothing",
        "fancon|Listed as doing nothing", "fanconautotype|Listed as doing nothing",
        "faninictrl|Listed as doing nothing", "fanpol|Listed as doing nothing",
        "fanservo|Listed as doing nothing", "thalttest|Listed as doing nothing"],
    "Memory / EEPROM": [
        "eepcsum|EEPROM checksum state", "eepromcheck |eepromcheck [id]", "eeprominit |eeprominit [id]",
        "r |r [offset] [length]", "r16 |r16 [offset] [length]", "r32 |r32 [offset] [length]",
        "r64 |r64 [offset] [length]", "r64d |r64d [offset] [length]", "w |w [offset] [value]",
        "w16 |w16 [offset] [value]", "w32 |w32 [offset] [value]", "w64 |w64 [offset] [value]",
        "rbe |rbe [offset] - read BE", "wbe |wbe [offset] [value] - write BE",
        "rrsxc |rrsxc [offset] [length] - read RSX", "wrsxc |wrsxc [offset] [value] - write RSX",
        "patchcsum|Patch checksum", "patchvereep|Patch version (EEPROM)", "patchverram|Patch version (RAM)",
        "printpatch|Print patch", "firmud|Firmware update"],
    "Diagnostics / other": [
        "diag |diag (send with no args for help)", "hdmi |hdmi (use help)", "hdmiid|HDMI IDs", "hdmiid2|HDMI IDs",
        "dve |dve help/set/save/show", "xdrdiag |xdrdiag start/info/result", "xiodiag|XIO diagnostics",
        "devpm |devpm ata/pci/pciex/rsx", "portscan |portscan [port]", "comm|Communication mode",
        "commt |commt help/start/stop/send", "cp |cp ready/busy/reset/beepremote...",
        "bepkt |bepkt show/set/unset/mode/debug/help", "printmode |printmode [0-3]", "LS|LabStation mode",
        "osbo|Unknown; sets 0x2000F60", "wmmto get|Watchdog timeout", "send |send [args]", "recv|Receive",
        "xrcv|Xmodem receive", "rtcreset|Reset clock", "scopen|Auth related", "scclose|Auth related",
        "scasv2|Auth related", "scagv2|Auth related"],
}

# Commands that write, erase, stop something important or have unclear effects.
RISKY = {"w", "w8", "w16", "w32", "w64", "wbe", "wrsxc", "eeprominit", "firmud", "clearerrlog",
         "clear_err", "rtcreset", "halt", "osbo", "syspowdown", "send", "stoplogerrtoeep",
         "stoplogerrtsk", "thermfatalmode", "therrclr", "tshutdowntime", "bepgoff", "powbtnmode",
         "shutdown", "boot", "bootenable", "servfan"}


# "Scan" sends only these. It is an allow-list of reads and help screens;
# serial numbers and console IDs are left out so the report can be shared.
SCAN_EXTERNAL = (
    ["VER"] + ["ERRLOG GET {:02X}".format(i) for i in range(32)] +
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


class Syscon:
    def __init__(self, port, mode):
        self.mode = mode
        self.ser = serial.Serial(port, BAUD[mode], timeout=0.1)

    def close(self):
        self.ser.close()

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

    def send(self, cmd):
        """Send one command, return the syscon's reply as text."""
        self.ser.reset_input_buffer()
        if self.mode == "CXR":
            packet = "C:{}:{}".format(csum(cmd), cmd)
            head = len("C:00:") + 10
            # long commands go out in small chunks
            chunks = [packet[:head]] + [packet[i:i + 15] for i in range(head, len(packet), 15)]
            chunks[-1] += "\r\n"
            for chunk in chunks:
                self.ser.write(chunk.encode("ascii"))
        elif self.mode == "SW":
            if len(cmd) >= 0x40:
                self.send("SETCMDLONG FF FF")
                self.ser.reset_input_buffer()
            self.ser.write("{}:{}\r\n".format(cmd, csum(cmd)).encode("ascii"))
        else:  # CXRF
            self.ser.write((cmd + "\r\n").encode("ascii"))
        return self._decode(self._read_reply())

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


class App:
    def __init__(self, root):
        self.root = root
        self.sc = None
        self.busy = False
        self.history, self.pos = [], 0
        self.scanning = self.stop_scan = self.authed = False
        root.title("PS3 Syscon")

        top = ttk.Frame(root, padding=6)
        top.pack(fill="x")
        ttk.Label(top, text="Port").pack(side="left")
        self.port = ttk.Combobox(top, width=22)
        self.port.pack(side="left", padx=4)
        ttk.Button(top, text="Refresh", command=self.refresh).pack(side="left")
        ttk.Label(top, text="Mode").pack(side="left", padx=(12, 4))
        self.mode = ttk.Combobox(top, values=list(BAUD), width=6, state="readonly")
        self.mode.set("CXR")
        self.mode.pack(side="left")
        self.connect_btn = ttk.Button(top, text="Connect", command=self.toggle)
        self.connect_btn.pack(side="left", padx=8)
        self.auth_btn = ttk.Button(top, text="Auth", command=self.do_auth, state="disabled")
        self.auth_btn.pack(side="left")

        self.hint = tk.StringVar(value=HELP)
        ttk.Label(root, textvariable=self.hint, padding=(6, 0, 6, 4)).pack(side="bottom", fill="x")
        body = ttk.Frame(root)
        body.pack(fill="both", expand=True)
        self.build_buttons(body).pack(side="right", fill="y", padx=(0, 6))
        console = ttk.Frame(body)
        console.pack(side="left", fill="both", expand=True)
        self.mode.bind("<<ComboboxSelected>>", self.select_tab)

        self.scan_btn = ttk.Button(top, text="Scan", command=self.scan, state="disabled")
        self.scan_btn.pack(side="left", padx=8)

        self.log = scrolledtext.ScrolledText(console, width=70, height=30, font="TkFixedFont", state="disabled")
        self.log.pack(fill="both", expand=True, padx=6)

        bottom = ttk.Frame(console, padding=6)
        bottom.pack(fill="x", before=self.log, side="bottom")
        self.entry = ttk.Entry(bottom, font="TkFixedFont")
        self.entry.pack(side="left", fill="x", expand=True)
        self.entry.bind("<Return>", lambda e: self.do_send())
        self.entry.bind("<Up>", lambda e: self.recall(-1))
        self.entry.bind("<Down>", lambda e: self.recall(1))
        self.send_btn = ttk.Button(bottom, text="Send", command=self.do_send, state="disabled")
        self.send_btn.pack(side="left", padx=(6, 0))
        self.refresh()

    def build_buttons(self, parent):
        """One scrollable tab of command buttons for each command set."""
        self.tabs = ttk.Notebook(parent)
        for title, groups in (("External (CXR)", EXTERNAL), ("Internal (CXRF / SW)", INTERNAL)):
            page = ttk.Frame(self.tabs)
            self.tabs.add(page, text=title)
            canvas = tk.Canvas(page, highlightthickness=0, yscrollincrement=20)
            bar = ttk.Scrollbar(page, orient="vertical", command=canvas.yview)
            canvas.configure(yscrollcommand=bar.set)
            bar.pack(side="right", fill="y")
            canvas.pack(side="left", fill="both", expand=True)
            inner = ttk.Frame(canvas, padding=4)
            canvas.create_window(0, 0, window=inner, anchor="nw")
            inner.bind("<Configure>", lambda e, c=canvas: c.configure(
                scrollregion=c.bbox("all"), width=e.width))
            row = 0
            for name, commands in groups.items():
                ttk.Label(inner, text=name, font="TkHeadingFont").grid(
                    row=row, column=0, columnspan=3, sticky="w", pady=(8, 2))
                row += 1
                for i, item in enumerate(commands):
                    button = self.command_button(inner, *item.split("|"))
                    button.grid(row=row + i // 3, column=i % 3, sticky="ew", padx=1, pady=1)
                row += (len(commands) + 2) // 3
            self.bind_wheel(canvas, canvas)
        return self.tabs

    def command_button(self, parent, cmd, hint):
        label = cmd.strip() + (" ..." if cmd.endswith(" ") else "")
        if is_risky(cmd):
            label = "! " + label
        button = ttk.Button(parent, text=label, command=lambda: self.click(cmd))
        button.bind("<Enter>", lambda e: self.hint.set(hint))
        button.bind("<Leave>", lambda e: self.hint.set(HELP))
        return button

    def bind_wheel(self, widget, canvas):
        def scroll(event):
            up = event.num == 4 or event.delta > 0
            canvas.yview_scroll(-3 if up else 3, "units")

        for event in ("<MouseWheel>", "<Button-4>", "<Button-5>"):
            widget.bind(event, scroll)
        for child in widget.winfo_children():
            self.bind_wheel(child, canvas)

    def click(self, cmd):
        """Fill the input box; send straight away if no arguments are needed."""
        self.entry.delete(0, "end")
        self.entry.insert(0, cmd)
        self.entry.focus_set()
        if not cmd.endswith(" "):
            self.do_send()

    def select_tab(self, event=None):
        self.tabs.select(0 if self.mode.get() == "CXR" else 1)

    def write(self, text):
        self.log.config(state="normal")
        self.log.insert("end", text + "\n")
        self.log.see("end")
        self.log.config(state="disabled")

    def refresh(self):
        ports = [p.device for p in list_ports.comports()]
        self.port["values"] = ports
        if ports and not self.port.get():
            self.port.set(ports[-1])

    def toggle(self):
        if self.busy or self.scanning:
            return
        self.authed = False
        if self.sc:
            self.sc.close()
            self.sc = None
            self.write("Disconnected.")
        else:
            try:
                self.sc = Syscon(self.port.get(), self.mode.get())
            except Exception as e:
                messagebox.showerror("Connection failed", str(e))
                return
            self.write("Connected to {} ({}, {} baud).".format(
                self.port.get(), self.sc.mode, BAUD[self.sc.mode]))
        self.update_buttons()

    def update_buttons(self):
        ready = "normal" if self.sc and not self.busy and not self.scanning else "disabled"
        self.send_btn.config(state=ready)
        self.auth_btn.config(state=ready)
        self.connect_btn.config(text="Disconnect" if self.sc else "Connect",
                                state="disabled" if self.busy or self.scanning else "normal")
        self.scan_btn.config(text="Stop scan" if self.scanning else "Scan",
                             state="normal" if self.scanning else ready)

    def run(self, func, done=None):
        """Run serial I/O off the UI thread so the window stays responsive."""
        self.busy = True
        self.update_buttons()
        result = []

        def work():
            try:
                result.append(func())
            except Exception as e:
                result.append("Error: {}".format(e))

        thread = threading.Thread(target=work, daemon=True)
        thread.start()

        def poll():
            if thread.is_alive():
                self.root.after(50, poll)
                return
            self.write(result[0])
            self.busy = False
            self.update_buttons()
            if done:
                done(result[0])

        poll()

    def do_send(self):
        cmd = self.entry.get().strip()
        if not cmd or self.busy or self.scanning:
            return
        if not self.sc:
            self.write("Not connected - '{}' was not sent.".format(cmd))
            return
        if is_risky(cmd) and not messagebox.askyesno(
                "Risky command", "This can change or erase syscon data, or affect power or cooling."
                "\n\nSend '{}'?".format(cmd), default="no"):
            return
        self.history.append(cmd)
        self.pos = len(self.history)
        self.entry.delete(0, "end")
        self.write("> " + cmd)
        self.run(lambda: self.sc.send(cmd))

    def do_auth(self):
        self.write("> auth")

        def done(reply):
            self.authed = reply == "Auth successful"

        self.run(self.sc.auth, done)

    def scan(self):
        """Send every read-only command for this mode, then save the replies."""
        if self.scanning:
            self.stop_scan = True
            return
        if self.busy or not self.sc:
            return
        commands = SCAN_EXTERNAL if self.sc.mode == "CXR" else SCAN_INTERNAL
        if not messagebox.askokcancel(
                "Scan", "Send {} read-only commands?{}".format(
                    len(commands), "" if self.authed else
                    "\n\nYou have not authenticated, so many may be refused. Cancel and click Auth first.")):
            return
        self.scanning, self.stop_scan = True, False
        report = ["PS3 syscon scan - mode {}, authenticated: {}".format(
            self.sc.mode, "yes" if self.authed else "no")]
        queue = list(commands)

        def step():
            if self.stop_scan or not queue:
                self.finish_scan(report, len(queue))
                return
            cmd = queue.pop(0)
            self.write("> " + cmd)

            def done(reply):
                report.append("\n> {}\n{}".format(cmd, reply))
                # nothing back from the very first command: the link is down
                if len(report) == 2 and reply.startswith(("(no reply", "Error:")):
                    self.stop_scan = True
                step()

            self.run(lambda: self.sc.send(cmd), done)

        self.update_buttons()
        step()

    def finish_scan(self, report, remaining):
        self.scanning = False
        self.update_buttons()
        if remaining:
            report.append("\n(scan stopped early, {} commands not sent)".format(remaining))
        path = filedialog.asksaveasfilename(
            title="Save scan results", defaultextension=".txt",
            initialfile="syscon_scan.txt", filetypes=[("Text", "*.txt")])
        if not path:
            self.write("Scan results not saved.")
            return
        try:
            with open(path, "w", encoding="utf-8") as f:
                f.write("\n".join(report) + "\n")
            self.write("Saved to " + path)
        except OSError as e:
            messagebox.showerror("Could not save", str(e))

    def recall(self, step):
        if self.history:
            self.pos = max(0, min(len(self.history), self.pos + step))
            self.entry.delete(0, "end")
            if self.pos < len(self.history):
                self.entry.insert(0, self.history[self.pos])
        return "break"


if __name__ == "__main__":
    root = tk.Tk()
    App(root)
    root.mainloop()
