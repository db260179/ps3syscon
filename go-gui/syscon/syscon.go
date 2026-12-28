// Package syscon implements the PS3 syscon serial protocol: command
// framing, checksums and the AES auth handshake, for the three external
// console modes (CXR, SW, CXRF).
//
// Ported from python-gui/v3/ps3_syscon_gui.py, which adapted the protocol
// from db260179/ps3syscon (PS3-Uart-Guide-V2).
package syscon

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

// Baud rates per mode.
var Baud = map[string]int{"CXR": 57600, "SW": 57600, "CXRF": 115200}

var (
	sc2tb        = mustHex("71f03f184c01c5ebc3f6a22a42ba9525")
	tb2sc        = mustHex("907e730f4d4e0a0b7b75f030eb1d9d36")
	authValue    = mustHex("3350BD7820345C29056A223BA220B323")
	auth1rHeader = mustHex("10100000FFFFFFFF0000000000000000")
	auth2Header  = mustHex("10010000000000000000000000000000")
	zeroIV       = make([]byte, 16)
)

var auth1Body = "10" + strings.Repeat("0", 126)

const (
	// readPoll is how long a single Read may block while waiting for data.
	readPoll = 100 * time.Millisecond
	// quietPeriod ends a reply once the line has been silent this long.
	quietPeriod = 500 * time.Millisecond
	// DefaultTimeout is the default per-command reply timeout.
	DefaultTimeout = 5 * time.Second
)

var auth1Re = regexp.MustCompile(`(?i)` + hex.EncodeToString(auth1rHeader) + `[0-9a-f]{96}`)

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 16 {
		panic("bad 16-byte hex constant: " + s)
	}
	return b
}

// Csum returns the two-hex-digit sum of the ASCII bytes, as the syscon
// protocol expects.
func Csum(text string) string {
	s := 0
	for i := 0; i < len(text); i++ {
		s += int(text[i])
	}
	return fmt.Sprintf("%02X", s&0xFF)
}

// Risky lists command keywords that write, erase, stop something
// important or have unclear effects.
var Risky = map[string]bool{
	"w": true, "w8": true, "w16": true, "w32": true, "w64": true, "wbe": true, "wrsxc": true,
	"eeprominit": true, "firmud": true, "clearerrlog": true, "clear_err": true,
	"rtcreset": true, "halt": true, "osbo": true, "syspowdown": true, "send": true,
	"stoplogerrtoeep": true, "stoplogerrtsk": true, "thermfatalmode": true, "therrclr": true,
	"tshutdowntime": true, "bepgoff": true, "powbtnmode": true, "shutdown": true,
	"boot": true, "bootenable": true, "servfan": true,
}

// IsRisky reports whether a command should ask for confirmation before
// being sent.
func IsRisky(cmd string) bool {
	words := strings.Fields(strings.ToLower(cmd))
	if len(words) == 0 {
		return false
	}
	if Risky[words[0]] {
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

// Port is the serial connection the protocol runs over. *serial.Serial
// from github.com/intrange/serial satisfies it; tests use fakes.
// Reads must be non-blocking-ish: a Read with no data available should
// return quickly (e.g. after a ~100 ms read timeout).
type Port interface {
	io.Reader
	io.Writer
	Flush() error
	ResetInputBuffer() error
	Close() error
}

// Syscon is one open serial connection to a syscon.
type Syscon struct {
	Mode string
	port Port
}

// NewWithPort wraps an existing Port (tests, embedded use).
func NewWithPort(p Port, mode string) *Syscon {
	return &Syscon{Mode: mode, port: p}
}

// Close releases the port. Safe to call more than once.
func (s *Syscon) Close() {
	if s.port != nil {
		s.port.Close()
		s.port = nil
	}
}

func (s *Syscon) readReply(timeout time.Duration) string {
	var data []byte
	start, last := time.Now(), time.Now()
	for time.Since(start) < timeout {
		buf := make([]byte, 4096)
		n, _ := s.port.Read(buf)
		if n > 0 {
			data = append(data, buf[:n]...)
			last = time.Now()
		} else if data != nil && time.Since(last) >= quietPeriod {
			break
		}
	}
	// decode("ascii", "ignore")
	var b strings.Builder
	for _, r := range string(data) {
		if r < 0x80 {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// Send sends one command and returns the syscon's reply as text.
// The returned string is the decoded (framing stripped, checksum
// verified) reply; framing problems come back as "(bad frame ...)" /
// "(no reply ...)" strings, matching the Python version.
func (s *Syscon) Send(cmd string, timeout time.Duration) (string, error) {
	if s.port == nil {
		return "", fmt.Errorf("not connected")
	}
	s.port.ResetInputBuffer()
	switch s.Mode {
	case "CXR":
		packet := "C:" + Csum(cmd) + ":" + cmd
		head := len("C:00:") + 10
		if head > len(packet) {
			head = len(packet)
		}
		// long commands go out in small chunks
		chunks := []string{packet[:head]}
		for i := head; i < len(packet); i += 15 {
			end := i + 15
			if end > len(packet) {
				end = len(packet)
			}
			chunks = append(chunks, packet[i:end])
		}
		chunks[len(chunks)-1] += "\r\n"
		for _, c := range chunks {
			if _, err := s.port.Write([]byte(c)); err != nil {
				return "", err
			}
		}
	case "SW":
		if len(cmd) >= 0x40 {
			if _, err := s.Send("SETCMDLONG FF FF", timeout); err != nil {
				return "", err
			}
			s.port.ResetInputBuffer()
		}
		if _, err := s.port.Write([]byte(cmd + ":" + Csum(cmd) + "\r\n")); err != nil {
			return "", err
		}
	default: // CXRF
		if _, err := s.port.Write([]byte(cmd + "\r\n")); err != nil {
			return "", err
		}
	}
	s.port.Flush()
	return s.decode(s.readReply(timeout)), nil
}

// decode strips framing and verifies checksums. CXRF is plain text.
func (s *Syscon) decode(reply string) string {
	if reply == "" {
		return "(no reply - check wiring, mode, and that the PS3 has standby power)"
	}
	switch s.Mode {
	case "CXR":
		parts := strings.SplitN(reply, ":", 3)
		if len(parts) == 3 && (parts[0] == "R" || parts[0] == "E") && parts[1] == Csum(parts[2]) {
			return parts[2]
		}
	case "SW":
		lines := strings.Split(reply, "\n")
		out := make([]string, 0, len(lines))
		ok := true
		for _, line := range lines {
			line = strings.TrimSuffix(line, "\r")
			i := strings.LastIndex(line, ":")
			if i < 0 {
				ok = false
				break
			}
			text, cs := line[:i], line[i+1:]
			if cs != Csum(text) && cs != Csum(text+"\n") {
				ok = false
				break
			}
			out = append(out, text)
		}
		if ok {
			return strings.Join(out, "\n")
		}
	default:
		return reply
	}
	return "(bad frame or checksum) " + reply
}

func aesCBC(key, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	cipher.NewCBCEncrypter(block, zeroIV).CryptBlocks(out, data)
	return out, nil
}

func aesCBCDecrypt(key, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, zeroIV).CryptBlocks(out, data)
	return out, nil
}

// Auth runs the two-step AES handshake and reports the outcome.
func (s *Syscon) Auth() string {
	var reply string
	if s.Mode == "CXRF" {
		reply, _ = s.Send("scopen", DefaultTimeout)
		if !strings.Contains(reply, "SC_READY") {
			return "Auth failed: no SC_READY from scopen"
		}
		reply, _ = s.Send(auth1Body, DefaultTimeout)
	} else {
		reply, _ = s.Send("AUTH1 "+auth1Body, DefaultTimeout)
	}

	match := auth1Re.FindString(reply)
	if match == "" {
		return "Auth failed: unexpected AUTH1 reply:\n" + reply
	}
	raw, err := hex.DecodeString(match)
	if err != nil {
		return "Auth failed: unexpected AUTH1 reply:\n" + reply
	}
	body := raw[0x10:]
	data, err := aesCBCDecrypt(sc2tb, body)
	if err != nil {
		return "Auth failed: AUTH1 reply did not decrypt correctly"
	}
	if !bytesEqual(data[0x8:0x10], zeroIV[:8]) ||
		!bytesEqual(data[0x10:0x20], authValue) ||
		!bytesEqual(data[0x20:0x30], zeroIV[:16]) {
		return "Auth failed: AUTH1 reply did not decrypt correctly"
	}
	// new = data[8:16] + data[0:8] + zero + zero
	newBlock := make([]byte, 16)
	copy(newBlock[0:8], data[0x8:0x10])
	copy(newBlock[8:16], data[0:0x8])
	ct, err := aesCBC(tb2sc, newBlock)
	if err != nil {
		return "Auth failed: " + err.Error()
	}
	auth2 := strings.ToUpper(hex.EncodeToString(append(append([]byte{}, auth2Header...), ct...)))

	if s.Mode == "CXRF" {
		reply, _ = s.Send(auth2, DefaultTimeout)
		if strings.Contains(reply, "SC_SUCCESS") {
			return "Auth successful"
		}
	} else {
		reply, _ = s.Send("AUTH2 "+auth2, DefaultTimeout)
		fields := strings.Fields(reply)
		if len(fields) >= 2 && fields[0] == "OK" && fields[1] == "00000000" {
			return "Auth successful"
		}
	}
	return "Auth failed:\n" + reply
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
