package main

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestSSDPSocketAcceptsSelectedInterface(t *testing.T) {
	networkInterface, localIP, err := chooseInterface("")
	if err != nil {
		t.Skip(err)
	}
	socket, err := net.ListenUDP("udp4", &net.UDPAddr{IP: localIP})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	if err := configureSSDPSocket(socket, networkInterface); err != nil {
		t.Fatal(err)
	}
}

func TestChooseInterfaceSkipsTunnelAndPrefersLAN(t *testing.T) {
	interfaces := []net.Interface{
		{Name: "utun4", Flags: net.FlagUp | net.FlagMulticast | net.FlagPointToPoint | net.FlagRunning},
		{Name: "bridge100", Flags: net.FlagUp | net.FlagBroadcast | net.FlagMulticast | net.FlagRunning},
		{Name: "en0", Flags: net.FlagUp | net.FlagBroadcast | net.FlagMulticast | net.FlagRunning},
	}
	addrs := map[string][]net.Addr{
		"utun4":     {&net.IPNet{IP: net.ParseIP("10.0.0.2"), Mask: net.CIDRMask(24, 32)}},
		"bridge100": {&net.IPNet{IP: net.ParseIP("192.168.64.1"), Mask: net.CIDRMask(24, 32)}},
		"en0":       {&net.IPNet{IP: net.ParseIP("192.168.50.153"), Mask: net.CIDRMask(24, 32)}},
	}

	selected, ip, err := chooseInterfaceFrom("", interfaces, func(iface net.Interface) ([]net.Addr, error) {
		return addrs[iface.Name], nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if selected.Name != "en0" || ip.String() != "192.168.50.153" {
		t.Fatalf("got interface %q (%s), want en0 (192.168.50.153)", selected.Name, ip)
	}

	onlyTunnel := []net.Interface{interfaces[0]}
	if _, _, err := chooseInterfaceFrom("", onlyTunnel, func(iface net.Interface) ([]net.Addr, error) {
		return addrs[iface.Name], nil
	}); err == nil {
		t.Fatal("expected tunnel-only interfaces to be rejected")
	}

	explicit, ip, err := chooseInterfaceFrom("bridge100", interfaces, func(iface net.Interface) ([]net.Addr, error) {
		return addrs[iface.Name], nil
	})
	if err != nil || explicit.Name != "bridge100" || ip.String() != "192.168.64.1" {
		t.Fatalf("explicit interface failed: %v, %v, %v", explicit, ip, err)
	}
}

func TestSSDPAliveLoopbackMarksMulticastVerified(t *testing.T) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	statuses := make(chan bool, 4)
	server := &ssdpServer{
		group:             conn.LocalAddr().(*net.UDPAddr),
		receiver:          conn,
		sender:            conn,
		ifaceName:         "lo0",
		location:          "http://127.0.0.1:1338/device.xml",
		udn:               "uuid:test-udn",
		targets:           []ssdpTarget{{typeName: "upnp:rootdevice", usn: "uuid:test-udn::upnp:rootdevice"}},
		selfCheckTimeout:  60 * time.Millisecond,
		onMulticastStatus: func(blocked bool) { statuses <- blocked },
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		server.run(ctx)
		close(done)
	}()

	deadline := time.Now().Add(time.Second)
	for !server.multicastSeen.Load() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !server.multicastSeen.Load() {
		cancel()
		<-done
		t.Fatal("expected own ssdp:alive packet to mark multicast verified")
	}
	select {
	case blocked := <-statuses:
		cancel()
		<-done
		t.Fatalf("unexpected multicast status callback: %v", blocked)
	case <-time.After(100 * time.Millisecond):
	}
	cancel()
	<-done
}

func TestSSDPMulticastBlockedAndRecoveryCallback(t *testing.T) {
	receiver, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	sender, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		receiver.Close()
		t.Fatal(err)
	}
	sink, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		receiver.Close()
		sender.Close()
		t.Fatal(err)
	}
	defer sink.Close()

	statuses := make(chan bool, 4)
	server := &ssdpServer{
		group:             sink.LocalAddr().(*net.UDPAddr),
		receiver:          receiver,
		sender:            sender,
		ifaceName:         "en0",
		location:          "http://127.0.0.1:1338/device.xml",
		udn:               "uuid:test-udn",
		targets:           []ssdpTarget{{typeName: "upnp:rootdevice", usn: "uuid:test-udn::upnp:rootdevice"}},
		selfCheckTimeout:  40 * time.Millisecond,
		onMulticastStatus: func(blocked bool) { statuses <- blocked },
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		server.run(ctx)
		close(done)
	}()
	defer func() {
		cancel()
		<-done
	}()

	select {
	case blocked := <-statuses:
		if !blocked {
			t.Fatal("expected initial blocked=true status")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for blocked=true status")
	}

	alive := "NOTIFY * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nNTS: ssdp:alive\r\nUSN: uuid:test-udn::upnp:rootdevice\r\n\r\n"
	if _, err := sender.WriteToUDP([]byte(alive), receiver.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	select {
	case blocked := <-statuses:
		if blocked {
			t.Fatal("expected recovery blocked=false status")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for recovery blocked=false status")
	}
}
