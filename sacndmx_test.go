package main

import (
	"testing"

	"github.com/Hundemeier/go-sacn/sacn"
)

func TestForOutput(t *testing.T) {
	packet := func(universe uint16, startCode byte, preview bool) sacn.DataPacket {
		p := sacn.NewDataPacket()
		p.SetUniverse(universe)
		p.SetDmxStartCode(startCode)
		p.SetPreviewData(preview)
		return p
	}
	tests := []struct {
		name string
		p    sacn.DataPacket
		want bool
	}{
		{"levels on our universe", packet(5, 0, false), true},
		{"another universe", packet(6, 0, false), false},
		{"per-channel priority", packet(5, 0xDD, false), false},
		{"preview data", packet(5, 0, true), false},
	}
	for _, tt := range tests {
		if got := forOutput(tt.p, 5); got != tt.want {
			t.Errorf("%s: forOutput = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestMulticastAddr(t *testing.T) {
	tests := map[uint16]string{
		1:     "239.255.0.1",
		255:   "239.255.0.255",
		256:   "239.255.1.0",
		63999: "239.255.249.255",
	}
	for u, want := range tests {
		if got := multicastAddr(u); got != want {
			t.Errorf("multicastAddr(%d) = %s, want %s", u, got, want)
		}
	}
}

func TestInterfaceWithAddrUnknown(t *testing.T) {
	// 192.0.2.0/24 is set aside for documentation: no interface has it.
	if ifi, err := interfaceWithAddr("192.0.2.1"); err == nil {
		t.Errorf("interfaceWithAddr(192.0.2.1) = %s, want an error", ifi.Name)
	}
}
