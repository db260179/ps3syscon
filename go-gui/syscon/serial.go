package syscon

import (
	"fmt"
	"io"

	serial "github.com/jacobsa/go-serial/serial"
)

// serialPort adapts the io.ReadWriteCloser from go-serial to the Port
// interface.
type serialPort struct{ io.ReadWriteCloser }

// Flush is a no-op: the syscon protocol needs no output flush.
func (s serialPort) Flush() error { return nil }

// ResetInputBuffer drains any pending input until the line is quiet.
func (s serialPort) ResetInputBuffer() error {
	buf := make([]byte, 4096)
	for {
		n, err := s.Read(buf)
		if n == 0 || err != nil {
			return nil
		}
	}
}

// OpenPort opens a real serial port at the mode's baud rate. Reads
// return after at most ~100 ms of silence, which the protocol layer
// uses to detect the end of a reply.
func OpenPort(path string, baud int) (Port, error) {
	p, err := serial.Open(serial.OpenOptions{
		PortName:            path,
		BaudRate:            uint(baud),
		DataBits:            8,
		StopBits:            1,
		InterCharacterTimeout: 100,
	})
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return serialPort{p}, nil
}

// New opens a serial port and wraps it in a Syscon.
func New(path, mode string) (*Syscon, error) {
	baud, ok := Baud[mode]
	if !ok {
		return nil, fmt.Errorf("unknown mode %q (want CXR, SW or CXRF)", mode)
	}
	p, err := OpenPort(path, baud)
	if err != nil {
		return nil, err
	}
	return &Syscon{Mode: mode, port: p}, nil
}
