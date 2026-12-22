package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"sacndmx/hardware"
	"syscall"

	"github.com/Hundemeier/go-sacn/sacn"
	"github.com/jessevdk/go-flags"
)

var CLIOptions struct {
	IPAddr    string `short:"s" long:"sacn-ip" default:"localhost" description:"Set sACN listener IP address"`
	ListIPs   bool   `short:"n" long:"list-ips" description:"List local IPs"`
	ListDevs  bool   `short:"l" long:"list-devices" description:"List output devices for selected output type"`
	Device    string `short:"d" long:"device" default:"" description:"Device serial number to connect to. (default: first encountered device)"`
	Reset     bool   `short:"r" long:"reset-on-timeout" description:"Drop DMX output to zero in case of sACN timeout"`
	Mode      string `short:"t" long:"device-type" default:"opendmx" description:"Output device type. Possible values are opendmx and uart"`
	Universe  uint16 `short:"u" long:"universe" default:"1" description:"sACN universe to send to the DMX output (1-63999)"`
	Multicast bool   `short:"m" long:"multicast" description:"Also receive the universe by multicast, on the network interface with the sACN listener IP address"`
}

var dmx hardware.Hardware

func main() {

	_, err := flags.Parse(&CLIOptions)
	if err != nil {
		// The parser has printed the help or the error already.
		if fe, ok := err.(*flags.Error); ok && fe.Type == flags.ErrHelp {
			os.Exit(0)
		}
		os.Exit(1) // Exit with code 1 if cli flags are not correct
	}
	if CLIOptions.Universe < 1 || CLIOptions.Universe > 63999 {
		fmt.Printf("sACN universe %d out of range: it is 1 to 63999\n", CLIOptions.Universe)
		os.Exit(1)
	}

	switch CLIOptions.Mode {
	case "uart":
		dmx, err = hardware.UartInit()
	case "opendmx":
		dmx, err = hardware.EnttecOpenDMXInit()
	default:
		fmt.Printf("unknown device type: %s. Bye.\n", CLIOptions.Mode)
		os.Exit(3)
	}

	if err != nil {
		fmt.Printf("Can't access hardware driver: %s\n", err)
		os.Exit(1)
	}

	if CLIOptions.ListDevs {
		if err := dmx.List(); err != nil {
			fmt.Println(err)
		}
		os.Exit(2)
	}

	if CLIOptions.Device != "" {
		if err := dmx.SelectDevice(CLIOptions.Device); err != nil {
			fmt.Printf("Device %s: %s\n", CLIOptions.Device, err)
			os.Exit(1)
		}
	}

	if CLIOptions.ListIPs {
		addrs, err := net.InterfaceAddrs()
		if err == nil {
			for _, address := range addrs {
				// check the address type and if it is not a loopback the display it
				if ipnet, ok := address.(*net.IPNet); ok {
					if ipnet.IP.To4() != nil {
						fmt.Printf("Local addr: %s\n", ipnet.IP.String())
					}
				}
			}
		}
		os.Exit(2)
	}

	recv, note, err := listen(CLIOptions.IPAddr, CLIOptions.Universe, CLIOptions.Multicast)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("sACN-DMX is starting...")

	if err := dmx.Connect(); err == nil {
		fmt.Printf("Using %s (%s)\n", dmx.GetDescription(), dmx.GetSerial())
	} else {
		fmt.Printf("Error connecting to device, %s\n", err)
		os.Exit(1)
	}

	recv.SetOnChangeCallback(func(old sacn.DataPacket, newD sacn.DataPacket) {
		if !forOutput(newD, CLIOptions.Universe) {
			return
		}
		data := newD.Data()
		for i := 0; i < len(data); i++ {
			dmx.SetChannel((int16)(i+1), data[i])
		}
	})
	recv.SetTimeoutCallback(func(univ uint16) {
		if univ != CLIOptions.Universe {
			return
		}
		fmt.Println("Timeout detected on universe", univ)
		// Drop all DMX channels to zero on timeout
		if CLIOptions.Reset {
			for i := 0; i < 512; i++ {
				dmx.SetChannel((int16)(i+1), 0)
			}
		}
	})
	recv.Start()
	if note != "" {
		fmt.Printf("sACN listener started on %s, universe %d, %s\n", CLIOptions.IPAddr, CLIOptions.Universe, note)
	} else {
		fmt.Printf("sACN listener started on %s, universe %d\n", CLIOptions.IPAddr, CLIOptions.Universe)
	}

	// Ctrl-C or SIGTERM stops the tool: the device is closed after the
	// frame being sent. A second one, should that hang, stops it at once.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go dmx.Run()
	fmt.Printf("DMX stream started on %s (%s)\n", dmx.GetDescription(), dmx.GetSerial())

	<-stop
	signal.Stop(stop)
	fmt.Println("sACN-DMX is stopping...")
	recv.Close()
	if err := dmx.Close(); err != nil {
		fmt.Printf("Error closing device, %s\n", err)
		os.Exit(1)
	}
	fmt.Println("Stopped")
}

// forOutput reports whether packet p holds levels for the DMX output of
// the universe. A non-zero start code carries something else, like the
// per-channel priorities some consoles send as 0xDD, and preview data is
// not meant for the stage.
func forOutput(p sacn.DataPacket, universe uint16) bool {
	return p.Universe() == universe && p.DmxStartCode() == 0 && !p.PreviewData()
}
