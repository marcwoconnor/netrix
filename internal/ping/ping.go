package ping

import (
	"fmt"
	"math"
	"net"
	"os"
	"sync"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

type Stats struct {
	Sent     int
	Received int
	Lost     int
	Min      time.Duration
	Max      time.Duration
	Avg      time.Duration
	Jitter   time.Duration
	Last     time.Duration
	LossPct  float64
	History  []time.Duration // recent RTTs for sparkline
}

type Result struct {
	Seq int
	RTT time.Duration
	TTL int
	Err error
}

type Pinger struct {
	target   string
	addr     *net.IPAddr
	interval time.Duration
	stop     chan struct{}
	mu       sync.RWMutex
	stats    Stats
	results  chan Result
	seq      int
	rtts     []time.Duration
	network  string // "ip4:icmp" or "udp4"
	id       int
}

func New(target string, interval time.Duration) (*Pinger, error) {
	addr, err := net.ResolveIPAddr("ip4", target)
	if err != nil {
		return nil, err
	}
	return &Pinger{
		target:   target,
		addr:     addr,
		interval: interval,
		stop:     make(chan struct{}),
		results:  make(chan Result, 100),
		id:       os.Getpid() & 0xffff,
	}, nil
}

func (p *Pinger) Target() string        { return p.target }
func (p *Pinger) Addr() string          { return p.addr.String() }
func (p *Pinger) Results() <-chan Result { return p.results }

func (p *Pinger) Stats() Stats {
	p.mu.RLock()
	defer p.mu.RUnlock()
	s := p.stats
	s.History = make([]time.Duration, len(p.stats.History))
	copy(s.History, p.stats.History)
	return s
}

func (p *Pinger) Stop() {
	select {
	case <-p.stop:
	default:
		close(p.stop)
	}
}

func (p *Pinger) Run() {
	// open a persistent connection
	p.network = "ip4:icmp"
	conn, err := icmp.ListenPacket(p.network, "0.0.0.0")
	if err != nil {
		p.network = "udp4"
		conn, err = icmp.ListenPacket(p.network, "0.0.0.0")
		if err != nil {
			// can't open any ICMP socket — record errors
			p.results <- Result{Seq: 0, Err: fmt.Errorf("cannot open ICMP socket: %v", err)}
			return
		}
	}
	defer conn.Close()

	// start receiver goroutine
	type reply struct {
		n    int
		data []byte
		err  error
	}
	replies := make(chan reply, 10)

	go func() {
		for {
			rb := make([]byte, 1500)
			n, _, err := conn.ReadFrom(rb)
			select {
			case <-p.stop:
				return
			case replies <- reply{n: n, data: rb, err: err}:
			}
		}
	}()

	// track in-flight pings for RTT calculation
	type inflight struct {
		sent time.Time
	}
	pending := make(map[int]inflight)
	var pendingMu sync.Mutex

	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-p.stop:
			return

		case <-ticker.C:
			p.mu.Lock()
			seq := p.seq
			p.seq++
			p.stats.Sent++
			p.mu.Unlock()

			msg := icmp.Message{
				Type: ipv4.ICMPTypeEcho,
				Code: 0,
				Body: &icmp.Echo{
					ID:   p.id,
					Seq:  seq,
					Data: []byte("NETRIX"),
				},
			}
			wb, err := msg.Marshal(nil)
			if err != nil {
				p.recordLoss(seq, err)
				continue
			}

			// correct address type per network
			var dst net.Addr
			if p.network == "udp4" {
				dst = &net.UDPAddr{IP: p.addr.IP}
			} else {
				dst = p.addr
			}

			pendingMu.Lock()
			pending[seq] = inflight{sent: time.Now()}
			pendingMu.Unlock()

			if _, err := conn.WriteTo(wb, dst); err != nil {
				pendingMu.Lock()
				delete(pending, seq)
				pendingMu.Unlock()
				p.recordLoss(seq, err)
			}

		case r := <-replies:
			if r.err != nil {
				continue // read error, skip
			}
			rm, err := icmp.ParseMessage(1, r.data[:r.n])
			if err != nil {
				continue
			}
			if rm.Type != ipv4.ICMPTypeEchoReply {
				continue
			}
			echo, ok := rm.Body.(*icmp.Echo)
			if !ok || echo.ID != p.id {
				continue
			}

			pendingMu.Lock()
			inf, found := pending[echo.Seq]
			if found {
				delete(pending, echo.Seq)
			}
			pendingMu.Unlock()

			if found {
				rtt := time.Since(inf.sent)
				p.recordSuccess(echo.Seq, rtt)
			}
		}
	}
}

func (p *Pinger) recordSuccess(seq int, rtt time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.stats.Received++
	p.stats.Last = rtt
	p.rtts = append(p.rtts, rtt)

	if rtt < p.stats.Min || p.stats.Min == 0 {
		p.stats.Min = rtt
	}
	if rtt > p.stats.Max {
		p.stats.Max = rtt
	}

	total := time.Duration(0)
	for _, r := range p.rtts {
		total += r
	}
	p.stats.Avg = total / time.Duration(len(p.rtts))

	if len(p.rtts) > 1 {
		var sumDev float64
		avg := float64(p.stats.Avg)
		for _, r := range p.rtts {
			sumDev += math.Abs(float64(r) - avg)
		}
		p.stats.Jitter = time.Duration(sumDev / float64(len(p.rtts)))
	}

	p.stats.Lost = p.stats.Sent - p.stats.Received
	if p.stats.Sent > 0 {
		p.stats.LossPct = float64(p.stats.Lost) / float64(p.stats.Sent) * 100
	}

	const maxHist = 60
	p.stats.History = append(p.stats.History, rtt)
	if len(p.stats.History) > maxHist {
		p.stats.History = p.stats.History[len(p.stats.History)-maxHist:]
	}

	p.results <- Result{Seq: seq, RTT: rtt}
}

func (p *Pinger) recordLoss(seq int, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.stats.Lost = p.stats.Sent - p.stats.Received
	if p.stats.Sent > 0 {
		p.stats.LossPct = float64(p.stats.Lost) / float64(p.stats.Sent) * 100
	}

	p.results <- Result{Seq: seq, Err: err}
}
