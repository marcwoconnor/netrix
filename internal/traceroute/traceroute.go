package traceroute

import (
	"fmt"
	"net"
	"os"
	"sync"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

type Hop struct {
	TTL     int
	Addr    string
	Host    string
	RTT     time.Duration
	Reached bool
	Err     error
}

type Tracer struct {
	target string
	addr   *net.IPAddr
	maxTTL int
}

func New(target string, maxTTL int) (*Tracer, error) {
	addr, err := net.ResolveIPAddr("ip4", target)
	if err != nil {
		return nil, err
	}
	if maxTTL <= 0 {
		maxTTL = 30
	}
	return &Tracer{target: target, addr: addr, maxTTL: maxTTL}, nil
}

// Run performs traceroute and sends hops to the channel as discovered.
// Closes the channel when done.
func (t *Tracer) Run(hops chan<- Hop) {
	defer close(hops)

	var wg sync.WaitGroup
	results := make([]Hop, t.maxTTL)

	for ttl := 1; ttl <= t.maxTTL; ttl++ {
		wg.Add(1)
		go func(ttl int) {
			defer wg.Done()
			results[ttl-1] = t.probe(ttl)
		}(ttl)
	}
	wg.Wait()

	for _, h := range results {
		hops <- h
		if h.Reached {
			return
		}
	}
}

func (t *Tracer) probe(ttl int) Hop {
	// try privileged raw socket first, fall back to udp4
	network := "ip4:icmp"
	conn, err := icmp.ListenPacket(network, "0.0.0.0")
	if err != nil {
		network = "udp4"
		conn, err = icmp.ListenPacket(network, "0.0.0.0")
		if err != nil {
			return Hop{TTL: ttl, Err: fmt.Errorf("listen: %v", err)}
		}
	}
	defer conn.Close()

	// set TTL on the raw IPv4 packet conn
	if pc := conn.IPv4PacketConn(); pc != nil {
		pc.SetTTL(ttl)
	}

	msg := icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			ID:   (os.Getpid() + ttl) & 0xffff,
			Seq:  ttl,
			Data: []byte("NETRIX-TRACE"),
		},
	}
	wb, err := msg.Marshal(nil)
	if err != nil {
		return Hop{TTL: ttl, Err: err}
	}

	conn.SetDeadline(time.Now().Add(3 * time.Second))
	start := time.Now()

	// correct address type per network
	var dst net.Addr
	if network == "udp4" {
		dst = &net.UDPAddr{IP: t.addr.IP}
	} else {
		dst = t.addr
	}

	if _, err := conn.WriteTo(wb, dst); err != nil {
		return Hop{TTL: ttl, Err: err}
	}

	rb := make([]byte, 1500)
	n, peer, err := conn.ReadFrom(rb)
	if err != nil {
		return Hop{TTL: ttl, Addr: "*", Host: "*"}
	}
	rtt := time.Since(start)

	rm, err := icmp.ParseMessage(1, rb[:n])
	if err != nil {
		return Hop{TTL: ttl, Err: err}
	}

	peerIP := ""
	if peer != nil {
		peerIP = peer.String()
	}

	host := resolveHost(peerIP)

	hop := Hop{
		TTL:  ttl,
		Addr: peerIP,
		Host: host,
		RTT:  rtt,
	}

	if rm.Type == ipv4.ICMPTypeEchoReply {
		hop.Reached = true
	}

	return hop
}

func resolveHost(ip string) string {
	if ip == "" || ip == "*" {
		return "*"
	}
	names, err := net.LookupAddr(ip)
	if err != nil || len(names) == 0 {
		return ip
	}
	return names[0]
}
