package hardware

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"go.bug.st/serial"
)

var dmxMode = serial.Mode{
	BaudRate: 250000,
	DataBits: 8,
	Parity:   serial.NoParity,
	StopBits: 2,
}

type UART struct {
	selected int
	ports    []string
	port     serial.Port
	mu       sync.Mutex // guards channel: sACN sets it while Run sends it
	channel  []byte
	buffer   []byte
}

func UartInit() (*UART, error) {
	u := new(UART)
	if ports, err := serial.GetPortsList(); err == nil {
		u.ports = ports
		return u, nil
	} else {
		return nil, err
	}
}

func (d *UART) List() error {
	if len(d.ports) != 0 {
		for i := range d.ports {
			fmt.Printf("Port %d: %s\n", i, d.ports[i])
		}
		return nil
	} else {
		return errors.New("no ports found")
	}

}

func (d *UART) GetSerial() string {
	return d.ports[d.selected]
}

func (d *UART) GetDescription() string {
	return "generic UART"
}

func (d *UART) SelectDevice(name string) error {
	for i := range d.ports {
		if d.ports[i] == name {
			d.selected = i
			return nil
		}
	}
	return errors.New("specified device not found")
}

func (d *UART) Connect() error {
	// Connect method establishes a connection to a device
	if len(d.ports) != 0 {
		port, err := serial.Open(d.ports[d.selected], &dmxMode)
		if err != nil {
			return err
		}
		d.port = port
		d.channel = make([]byte, 512)
		d.buffer = make([]byte, 513)
		return nil
	} else {
		return errors.New("no devices found")
	}
}

// method Close closes a device connection
func (d *UART) Close() error {
	return d.port.Close()
}

// method SetChannel sets given DMX channel a value
func (d *UART) SetChannel(index int16, data byte) error {
	if index < 1 || index > 512 {
		return fmt.Errorf("DMX channel %d out of range", index)
	}
	d.mu.Lock()
	d.channel[index-1] = data
	d.mu.Unlock()
	return nil
}

// Method run is intended to start as a goroutine and takes care of device communication
func (d *UART) Run() {
	for {
		if err := d.render(); err != nil {
			fmt.Printf("Error rendering DMX: %s\n", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// private methods section

// DMX frame timing. The standard asks for a break of at least 88 µs and a
// mark after break of at least 8 µs (12 µs for transmitters); these leave
// a margin. Sleeps last at least this long, which is the side DMX allows.
const (
	dmxBreak          = 176 * time.Microsecond
	dmxMarkAfterBreak = 16 * time.Microsecond
)

// method Render processes the DMX magic: a frame starts with a break and
// a mark after break, then the start code and the channels.
func (d *UART) render() error {
	d.mu.Lock()
	copy(d.buffer[1:], d.channel)
	d.mu.Unlock()
	// Write only queues the frame: the break must wait until the last one
	// has left the wire, or it cuts it short.
	if err := d.port.Drain(); err != nil {
		return err
	}
	if err := d.port.Break(dmxBreak); err != nil {
		return err
	}
	time.Sleep(dmxMarkAfterBreak)
	if _, err := d.port.Write(d.buffer); err != nil {
		return err
	}
	return nil
}
