package syscon

import (
	"fmt"
	"time"

	serial "go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

// PortInfo describes one available serial port.
type PortInfo struct {
	Name         string
	Product      string
	Manufacturer string
}

// Label is the display form: path plus the USB product name when the
// kernel knows it.
func (p PortInfo) Label() string {
	desc := p.Product
	if desc == "" {
		desc = p.Manufacturer
	}
	if desc != "" {
		return fmt.Sprintf("%s  —  %s", p.Name, desc)
	}
	return p.Name
}

type serialPort struct {
	serial.Port
}

// Flush is a no-op: the syscon protocol needs no output flush.
func (s serialPort) Flush() error { return nil }

// OpenPort opens a real serial port at the given baud rate. Reads
// return after at most ~100 ms of silence, which the protocol layer
// uses to detect the end of a reply.
func OpenPort(path string, baud int) (Port, error) {
	p, err := serial.Open(path, &serial.Mode{
		BaudRate: baud,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	})
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if err := p.SetReadTimeout(100 * time.Millisecond); err != nil {
		p.Close()
		return nil, fmt.Errorf("set read timeout: %w", err)
	}
	return serialPort{p}, nil
}

// ListPorts returns the serial ports on this machine, with USB product
// names where the kernel knows them.
func ListPorts() ([]PortInfo, error) {
	details, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	infos := make([]PortInfo, 0, len(details))
	for _, d := range details {
		infos = append(infos, PortInfo{
			Name:         d.Name,
			Product:      d.Product,
			Manufacturer: d.Manufacturer,
		})
	}
	return infos, nil
}

// New opens a serial port and wraps it in a Syscon.
func New(path, mode string) (*Syscon, error) {
	baud, ok := Baud[mode]
	if !ok {
		return nil, fmt.Errorf("unknown mode %q (want CXR, SW or CXRF)", mode)
	}
	port, err := OpenPort(path, baud)
	if err != nil {
		return nil, err
	}
	return &Syscon{Mode: mode, port: port}, nil
}
