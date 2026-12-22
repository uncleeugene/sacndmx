package main

import (
	"errors"
	"fmt"
	"net"

	"github.com/Hundemeier/go-sacn/sacn"
)

// multicastAddr is the multicast group sACN sends universe u to (E1.31):
// 239.255, then the universe's high and low byte.
func multicastAddr(u uint16) string {
	return fmt.Sprintf("239.255.%d.%d", u>>8, u&0xff)
}

// listen opens the sACN receiver on address addr. With multicast it also
// joins the universe's multicast group on the interface that has addr,
// and says which group and interface in note.
//
// Multicast arrives addressed to the group, not to addr, and on linux and
// macOS a socket bound to one address gets only what is sent to it: so
// with multicast the socket is bound to every address, and unicast is
// taken on any of them too.
func listen(addr string, universe uint16, multicast bool) (recv *sacn.ReceiverSocket, note string, err error) {
	if !multicast {
		recv, err = sacn.NewReceiverSocket(addr, nil)
		return recv, "", err
	}
	ifi, err := interfaceWithAddr(addr)
	if err != nil {
		return nil, "", err
	}
	recv, err = sacn.NewReceiverSocket("", ifi)
	if err != nil {
		return nil, "", err
	}
	// No Close on failure: go-sacn's panics on a receiver not started,
	// and the tool stops anyway.
	if err := joinUniverse(recv, universe); err != nil {
		return nil, "", err
	}
	return recv, fmt.Sprintf("multicast %s on %s", multicastAddr(universe), ifi.Name), nil
}

// interfaceWithAddr finds the interface with IPv4 address addr, which can
// be a host name like localhost. It has to be up and able to multicast.
func interfaceWithAddr(addr string) (*net.Interface, error) {
	ip, err := net.ResolveIPAddr("ip4", addr)
	if err != nil {
		return nil, fmt.Errorf("multicast needs the address of a network interface: %w", err)
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	for i := range ifaces {
		ifi := &ifaces[i]
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.Equal(ip.IP) {
				switch {
				case ifi.Flags&net.FlagUp == 0:
					return nil, fmt.Errorf("network interface %s (%s) is down", ifi.Name, ip.IP)
				case ifi.Flags&net.FlagMulticast == 0:
					return nil, fmt.Errorf("network interface %s (%s) cannot multicast", ifi.Name, ip.IP)
				}
				return ifi, nil
			}
		}
	}
	return nil, fmt.Errorf("no network interface has address %s: see -n for the ones there are", ip.IP)
}

// joinUniverse joins the universe's multicast group, with the error that
// go-sacn panics with instead.
func joinUniverse(recv *sacn.ReceiverSocket, universe uint16) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New(fmt.Sprint(r))
		}
	}()
	recv.JoinUniverse(universe)
	return nil
}
