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
