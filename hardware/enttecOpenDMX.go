// This file implements Enttec Open DMX interface

package hardware

import (
	"errors"
	"fmt"
	"sync"
	"time"

	ftdi "github.com/uncleeugene/goftdi"
)

// Line properties are hardcoded because DMX line pearameters are hardcoded and won't change anyways
var lineProperties = ftdi.LineProperties{
	Bits:     ftdi.BITS_8,
	StopBits: ftdi.STOP_2,
	Parity:   ftdi.NONE,
}

// EnttecOpenDMX is a structure representing openDMX entity
type EnttecOpenDMX struct {
	selected int
	devList  []ftdi.DeviceInfo
	device   *ftdi.Device
	loop     *loop
	close    sync.Once
	closeErr error
	mu       sync.Mutex // guards channel: sACN sets it while Run sends it
	channel  []byte
	buffer   []byte
}

// method Init looks up for available hardware devices
func EnttecOpenDMXInit() (*EnttecOpenDMX, error) {
	d := &EnttecOpenDMX{loop: newLoop()}
	dl, err := ftdi.GetDeviceList()
	d.devList = dl
	return d, err
}

func (d *EnttecOpenDMX) List() error {
	if len(d.devList) != 0 {
		for i := range d.devList {
			fmt.Printf("Device %d: %s (S/N %s)\n", i, d.devList[i].Description, d.devList[i].SerialNumber)
		}
		return nil
	} else {
		return errors.New("no devices found")
	}

}

func (d *EnttecOpenDMX) GetSerial() string {
	return d.devList[d.selected].SerialNumber
}

func (d *EnttecOpenDMX) GetDescription() string {
	return d.devList[d.selected].Description
}

// SelectDevice selects the device with the serial number, as given on
// this or another system: see sameSerial.
func (d *EnttecOpenDMX) SelectDevice(serial string) error {
	serials := make([]string, len(d.devList))
	for i := range d.devList {
		serials[i] = d.devList[i].SerialNumber
	}
	if i := findSerial(serials, serial); i >= 0 {
		d.selected = i
		return nil
	}
	return errors.New("OpenDMX: no device with selected S/N found")
}

// findSerial is the index of the serial number in list that given names,
// or -1. A serial number that matches exactly wins over one that matches
// only by sameSerial.
func findSerial(list []string, given string) int {
	for i, s := range list {
		if s == given {
			return i
		}
	}
	for i, s := range list {
		if sameSerial(s, given) {
			return i
		}
	}
	return -1
}

// sameSerial reports whether two serial numbers name the same interface
// of a chip, one perhaps listed on another system. On macOS and Linux
// every interface's serial number ends in its letter, A for the only
// interface of a single-interface chip, while D2XX on Windows adds a
// letter only for chips with several: one system's "A5069FNKA" is the
// other's "A5069FNK". Only the A can be missing, as B to D always come
// from a chip with several interfaces, which every system names the same.
func sameSerial(a, b string) bool {
	return a == b || a == b+"A" || b == a+"A"
}

func (d *EnttecOpenDMX) Connect() error {
	// Connect method establishes a connection to a device
	if len(d.devList) != 0 {
		dev, err := ftdi.Open(d.devList[d.selected])
		if err != nil {
			return err
		}
		if err := dev.SetLineProperty(lineProperties); err != nil {
			dev.Close()
			return err
		}
		if err := dev.SetBaudRate(250000); err != nil {
			dev.Close()
			return err
		}
		dev.Purge()
		d.device = dev
		d.channel = make([]byte, 512)
		d.buffer = make([]byte, 513)
		return nil
	} else {
		return errors.New("no devices found")
	}
}

// method Close stops Run, waiting for the frame being sent, then closes
// the device. Safe to call more than once, and before Connect.
func (d *EnttecOpenDMX) Close() error {
	d.close.Do(func() {
		d.loop.halt()
		if d.device != nil {
			d.closeErr = d.device.Close()
		}
	})
	return d.closeErr
}

// method SetChannel sets given DMX channel a value
func (d *EnttecOpenDMX) SetChannel(index int16, data byte) error {
	if index < 1 || index > 512 {
		return fmt.Errorf("DMX channel %d out of range", index)
	}
	d.mu.Lock()
	d.channel[index-1] = data
	d.mu.Unlock()
	return nil
}

// Method run is intended to start as a goroutine and takes care of device
// communication, until Close
func (d *EnttecOpenDMX) Run() {
	if d.device == nil {
		return
	}
	d.loop.run(50*time.Millisecond, func() {
		if err := d.render(); err != nil {
			fmt.Printf("Error rendering DMX: %s\n", err)
		}
	})
}

// private methods section

// method Render processes the DMX magic
func (d *EnttecOpenDMX) render() error {
	d.mu.Lock()
	copy(d.buffer[1:], d.channel)
	d.mu.Unlock()
	if err := d.device.SetBreakOn(lineProperties); err != nil {
		return err
	}
	if err := d.device.SetBreakOff(lineProperties); err != nil {
		return err
	}
	if _, err := d.device.Write(d.buffer); err != nil {
		return err
	}
	return nil
}
