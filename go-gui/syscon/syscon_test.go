package syscon

import (
	"bufio"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
)

// ------------------------------------------------------------- csum

func TestCsum(t *testing.T) {
	if got := Csum("VER"); got != fmt.Sprintf("%02X", (0x56+0x45+0x52)&0xFF) {
		t.Errorf("Csum(VER) = %s", got)
	}
	if got := Csum(""); got != "00" {
		t.Errorf("Csum(\"\") = %s", got)
	}
}

// --------------------------------------------------------- is_risky

func TestIsRisky(t *testing.T) {
	risky := []string{
		"w 3961 01 01", "W8 1000 01", "eeprominit 0",
		"FAN SETDUTY 5 5", "clear_err all", "shutdown",
	}
	for _, c := range risky {
		if !IsRisky(c) {
			t.Errorf("IsRicky(%q) = false, want true", c)
		}
	}
	safe := []string{"VER", "tmp 0", "bootbeep stat", "eepcsum", "ERRLOG GET 00"}
	for _, c := range safe {
		if IsRisky(c) {
			t.Errorf("IsRisky(%q) = true, want false", c)
		}
	}
}

// -------------------------------------------------------- fake port

// fakePort is an in-memory Port: Write accumulates, Read drains pending.
type fakePort struct {
	mu      sync.Mutex
	written []byte
	pending []byte
}

func (f *fakePort) Read(p []byte) (int, error) {
	f.mu.Lock()
	if len(f.pending) == 0 {
		f.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		return 0, nil
	}
	n := copy(p, f.pending)
	f.pending = f.pending[n:]
	f.mu.Unlock()
	return n, nil
}

func (f *fakePort) Write(p []byte) (int, error) {
	f.written = append(f.written, p...)
	return len(p), nil
}

func (f *fakePort) Flush() error            { return nil }
func (f *fakePort) ResetInputBuffer() error  { return nil }
func (f *fakePort) Close() error             { return nil }
func (f *fakePort) Written() string          { return string(f.written) }

func makeSC(mode, reply string) (*Syscon, *fakePort) {
	fp := &fakePort{pending: []byte(reply)}
	return NewWithPort(fp, mode), fp
}

// -------------------------------------------------------- CXR framing

func TestCXR(t *testing.T) {
	sc, fp := makeSC("CXR", "R:"+Csum("VER")+":VER")
	got, err := sc.Send("VER", time.Second)
	if err != nil || got != "VER" {
		t.Fatalf("CXR send: %q, %v", got, err)
	}
	if want := "C:" + Csum("VER") + ":VER\r\n"; fp.Written() != want {
		t.Errorf("CXR framing = %q, want %q", fp.Written(), want)
	}

	// long command chunking
	sc, fp = makeSC("CXR", "R:"+Csum("R 3900 100")+":R 3900 100")
	if _, err := sc.Send("R 3900 100", time.Second); err != nil {
		t.Fatal(err)
	}
	written := fp.Written()
	if !strings.HasSuffix(written, "\r\n") {
		t.Errorf("CXR long does not end CRLF: %q", written)
	}
	if strings.Count(written, "\r\n") != 1 || len(written) <= 15 {
		t.Errorf("CXR long not chunked: %q", written)
	}
	if repacked := strings.TrimSuffix(written, "\r\n"); repacked != "C:"+Csum("R 3900 100")+":R 3900 100" {
		t.Errorf("CXR chunks do not repack: %q", repacked)
	}

	// bad checksum
	sc, _ = makeSC("CXR", "R:FF:VER")
	got, _ = sc.Send("VER", time.Second)
	if !strings.HasPrefix(got, "(bad frame") {
		t.Errorf("CXR bad csum = %q", got)
	}

	// no reply
	sc, _ = makeSC("CXR", "")
	got, _ = sc.Send("VER", 300*time.Millisecond)
	if !strings.HasPrefix(got, "(no reply") {
		t.Errorf("CXR no reply = %q", got)
	}
}

// -------------------------------------------------------- SW framing

func TestSW(t *testing.T) {
	sc, fp := makeSC("SW", "VER:"+Csum("VER"))
	got, err := sc.Send("VER", time.Second)
	if err != nil || got != "VER" {
		t.Fatalf("SW send: %q, %v", got, err)
	}
	if want := "VER:" + Csum("VER") + "\r\n"; fp.Written() != want {
		t.Errorf("SW framing = %q, want %q", fp.Written(), want)
	}

	// multi-line reply
	sc, _ = makeSC("SW", "A:"+Csum("A")+"\nB:"+Csum("B"))
	got, _ = sc.Send("X", time.Second)
	if got != "A\nB" {
		t.Errorf("SW multiline = %q", got)
	}
}

// -------------------------------------------------------- CXRF plain

func TestCXRF(t *testing.T) {
	sc, fp := makeSC("CXRF", "VER OK 00000000")
	got, err := sc.Send("VER", time.Second)
	if err != nil || got != "VER OK 00000000" {
		t.Fatalf("CXRF: %q, %v", got, err)
	}
	if fp.Written() != "VER\r\n" {
		t.Errorf("CXRF framing = %q", fp.Written())
	}
}

// ---------------------------------------------------- close idempotent

func TestCloseIdempotent(t *testing.T) {
	closed := 0
	p := &closeCounting{fakePort: &fakePort{}, closeFn: func() { closed++ }}
	sc := NewWithPort(p, "CXR")
	sc.Close()
	sc.Close()
	if closed != 1 {
		t.Errorf("Close called underlying port %d times, want 1", closed)
	}
}

type closeCounting struct {
	*fakePort
	closeFn func()
}

func (c *closeCounting) Close() error { c.closeFn(); return nil }

// ---------------------------------------------------------- pty e2e

// fakeSysconMaster is a fake syscon on the pty master: it echoes commands
// with the right framing, buffering until a full line arrives. It exits
// when the slave side is closed (read error on the master).
func fakeSysconMaster(master *os.File, mode string) {
	buf := bufio.NewReader(master)
	for {
		line, err := buf.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.Trim(line, "\r\n")
		if line == "" {
			continue
		}
		switch mode {
		case "SW":
			cmd := strings.SplitN(line, ":", 2)[0]
			fmt.Fprintf(master, "%s:%s\r\n", cmd, Csum(cmd))
		case "CXR":
			body := line
			if strings.HasPrefix(line, "C:") {
				if parts := strings.SplitN(line, ":", 3); len(parts) == 3 {
					body = parts[2]
				}
			}
			fmt.Fprintf(master, "R:%s:%s\r\n", Csum(body), body)
		default:
			fmt.Fprintf(master, "%s OK\r\n", line)
		}
	}
}

// startPTY opens a pty, starts the fake syscon on the master, and returns
// a real Syscon over the slave (via New, i.e. the go-serial adapter — the
// actual production I/O path) plus a cleanup that stops the fake.
func startPTY(t *testing.T, mode string) (*Syscon, func()) {
	t.Helper()
	master, slave, err := pty.Open()
	if err != nil {
		t.Fatalf("pty.Open: %v", err)
	}
	done := make(chan struct{})
	go func() { fakeSysconMaster(master, mode); close(done) }()
	name := slave.Name()
	sc, err := New(name, mode)
	if err != nil {
		slave.Close()
		master.Close()
		t.Fatalf("New(%s, %s): %v", name, mode, err)
	}
	// go-serial holds its own open of the slave; drop our copy so that
	// sc.Close() drops the last ref and the master read gets EIO.
	slave.Close()
	cleanup := func() {
		sc.Close() // close slave -> master read errors -> fake exits
		<-done
		master.Close()
	}
	return sc, cleanup
}

func TestPtyE2E(t *testing.T) {
	for _, mode := range []string{"SW", "CXR", "CXRF"} {
		t.Run(mode, func(t *testing.T) {
			sc, cleanup := startPTY(t, mode)
			defer cleanup()

			expected := "VER"
			if mode == "CXRF" {
				expected = "VER OK"
			}
			reply, err := sc.Send("VER", 3*time.Second)
			if err != nil || reply != expected {
				t.Fatalf("e2e %s: %q, %v", mode, reply, err)
			}
			if mode == "SW" {
				long := "R " + strings.Repeat("0", 80)
				reply, err = sc.Send(long, 3*time.Second)
				if err != nil || reply != long {
					t.Fatalf("e2e SW long: %q, %v", reply, err)
				}
			}
		})
	}
}

// ------------------------------------------------------------- auth

func aesEncryptTest(key, data []byte) []byte {
	block, _ := aes.NewCipher(key)
	ct := make([]byte, len(data))
	cipher.NewCBCEncrypter(block, make([]byte, 16)).CryptBlocks(ct, data)
	return ct
}

func aesDecryptTest(key, data []byte) []byte {
	block, _ := aes.NewCipher(key)
	pt := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, make([]byte, 16)).CryptBlocks(pt, data)
	return pt
}

// authFakeCXR plays the syscon side of the CXR auth handshake and
// verifies the client's crypto is correct before answering OK.
func authFakeCXR(master *os.File, t *testing.T) {
	nonce := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	buf := bufio.NewReader(master)
	for {
		line, err := buf.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.Trim(line, "\r\n")
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			t.Errorf("auth fake: unframed line %q", line)
			continue
		}
		body := parts[2]
		switch {
		case strings.HasPrefix(body, "AUTH1 "):
			data := make([]byte, 48)
			copy(data[0:8], nonce)
			// data[8:16] zero; [16:32] VALUE; [32:48] zero
			copy(data[16:32], authValue)
			payload := hex.EncodeToString(append(append([]byte{}, auth1rHeader...), aesEncryptTest(sc2tb, data)...))
			fmt.Fprintf(master, "R:%s:%s\r\n", Csum(payload), payload)
		case strings.HasPrefix(body, "AUTH2 "):
			raw, err := hex.DecodeString(body[len("AUTH2 "):])
			if err != nil || len(raw) != 32 || !bytes.Equal(raw[:16], auth2Header) {
				t.Errorf("auth fake: bad AUTH2 frame %q", body)
				fmt.Fprintf(master, "R:%s:FAIL\r\n", Csum("FAIL"))
				return
			}
			pt := aesDecryptTest(tb2sc, raw[16:])
			expected := make([]byte, 16)
			copy(expected[8:16], nonce) // zero8 + nonce8
			if !bytes.Equal(pt, expected) {
				t.Errorf("auth fake: AUTH2 crypto mismatch: got %x want %x", pt, expected)
				fmt.Fprintf(master, "R:%s:FAIL\r\n", Csum("FAIL"))
				return
			}
			fmt.Fprintf(master, "R:%s:OK 00000000\r\n", Csum("OK 00000000"))
		default:
			t.Errorf("auth fake: unexpected command %q", body)
		}
	}
}

func TestAuthCXR(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { authFakeCXR(master, t); close(done) }()
	name := slave.Name()
	sc, err := New(name, "CXR")
	if err != nil {
		slave.Close()
		master.Close()
		t.Fatal(err)
	}
	slave.Close() // go-serial holds its own open; drop ours
	defer sc.Close()
	if got := sc.Auth(); got != "Auth successful" {
		t.Fatalf("Auth() = %q", got)
	}
	sc.Close()
	<-done
	master.Close()
}

// authFakeCXRF plays the syscon side of the CXRF (plain) auth handshake.
func authFakeCXRF(master *os.File, t *testing.T) {
	nonce := []byte{9, 8, 7, 6, 5, 4, 3, 2}
	buf := bufio.NewReader(master)
	for {
		line, err := buf.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.Trim(line, "\r\n")
		switch line {
		case "scopen":
			fmt.Fprint(master, "SC_READY\r\n")
		case auth1Body:
			data := make([]byte, 48)
			copy(data[0:8], nonce)
			copy(data[16:32], authValue)
			fmt.Fprintf(master, "%s\r\n", hex.EncodeToString(append(append([]byte{}, auth1rHeader...), aesEncryptTest(sc2tb, data)...)))
		default:
			raw, err := hex.DecodeString(line)
			if err != nil || len(raw) != 32 || !bytes.Equal(raw[:16], auth2Header) {
				t.Errorf("auth fake: bad AUTH2 %q", line)
				fmt.Fprint(master, "FAIL\r\n")
				return
			}
			pt := aesDecryptTest(tb2sc, raw[16:])
			expected := make([]byte, 16)
			copy(expected[8:16], nonce)
			if !bytes.Equal(pt, expected) {
				t.Errorf("auth fake: AUTH2 crypto mismatch: got %x want %x", pt, expected)
				fmt.Fprint(master, "FAIL\r\n")
				return
			}
			fmt.Fprint(master, "SC_SUCCESS\r\n")
		}
	}
}

func TestAuthCXRF(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { authFakeCXRF(master, t); close(done) }()
	name := slave.Name()
	sc, err := New(name, "CXRF")
	if err != nil {
		slave.Close()
		master.Close()
		t.Fatal(err)
	}
	slave.Close() // go-serial holds its own open; drop ours
	defer sc.Close()
	if got := sc.Auth(); got != "Auth successful" {
		t.Fatalf("Auth() = %q", got)
	}
	sc.Close()
	<-done
	master.Close()
}

// ------------------------------------------------- not connected

func TestSendNotConnected(t *testing.T) {
	sc := &Syscon{Mode: "CXR"}
	if _, err := sc.Send("VER", time.Second); err == nil {
		t.Error("Send on closed Syscon should error")
	}
}
