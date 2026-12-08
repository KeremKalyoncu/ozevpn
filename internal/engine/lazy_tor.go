package engine

import (
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

const defaultLazyTorIdleTimeout = 15 * time.Minute

// lazyTorProxy listens on an ephemeral loopback port for SOCKS5 traffic routed to tor-eu.
// It wakes tor.exe on demand when the first EU-locked domain connection arrives and stops
// tor.exe again after idleTimeout with zero active streams to keep RAM low.
type lazyTorProxy struct {
	ln          net.Listener
	port        int
	ensureTor   func() (int, error)
	sleepTor    func()
	dialTarget  func(port int) (net.Conn, error)
	idleTimeout time.Duration
	wakeMu      sync.Mutex
	stateMu     sync.Mutex
	torAwake    bool
	lastActive  time.Time
	activeConns atomic.Int64
	stopCh      chan struct{}
	closeOnce   sync.Once
}

func newLazyTorProxy(ensureTor func() (int, error), sleepTor func(), idleTimeout time.Duration) *lazyTorProxy {
	if idleTimeout <= 0 {
		idleTimeout = defaultLazyTorIdleTimeout
	}
	return &lazyTorProxy{
		ensureTor:   ensureTor,
		sleepTor:    sleepTor,
		idleTimeout: idleTimeout,
		dialTarget: func(port int) (net.Conn, error) {
			return net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 10*time.Second)
		},
		stopCh: make(chan struct{}),
	}
}

func (p *lazyTorProxy) start() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	p.ln = ln
	p.port = ln.Addr().(*net.TCPAddr).Port
	go p.acceptLoop()
	go p.idleLoop()
	return p.port, nil
}

func (p *lazyTorProxy) acceptLoop() {
	for {
		c, err := p.ln.Accept()
		if err != nil {
			return
		}
		go p.handleConn(c)
	}
}

func (p *lazyTorProxy) idleLoop() {
	interval := p.idleTimeout / 3
	if interval < 10*time.Millisecond {
		interval = 10 * time.Millisecond
	}
	if interval > time.Minute {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-p.stopCh:
			return
		case now := <-ticker.C:
			p.checkIdle(now)
		}
	}
}

func (p *lazyTorProxy) checkIdle(now time.Time) {
	if p.activeConns.Load() > 0 {
		return
	}
	p.stateMu.Lock()
	shouldSleep := p.torAwake && now.Sub(p.lastActive) >= p.idleTimeout
	if shouldSleep {
		p.torAwake = false
	}
	p.stateMu.Unlock()
	if shouldSleep && p.sleepTor != nil {
		p.sleepTor()
	}
}

func (p *lazyTorProxy) wakeAndGetPort() (int, error) {
	p.wakeMu.Lock()
	defer p.wakeMu.Unlock()
	port, err := p.ensureTor()
	if err != nil {
		return 0, err
	}
	p.stateMu.Lock()
	p.torAwake = true
	p.lastActive = time.Now()
	p.stateMu.Unlock()
	return port, nil
}

func (p *lazyTorProxy) handleConn(client net.Conn) {
	p.activeConns.Add(1)
	defer func() {
		p.stateMu.Lock()
		p.lastActive = time.Now()
		p.stateMu.Unlock()
		p.activeConns.Add(-1)
		_ = client.Close()
	}()

	port, err := p.wakeAndGetPort()
	if err != nil {
		return
	}
	upstream, err := p.dialTarget(port)
	if err != nil {
		return
	}
	defer upstream.Close()

	done := make(chan struct{}, 2)
	relay := func(dst io.Writer, src io.Reader) {
		_, _ = io.Copy(dst, src)
		done <- struct{}{}
	}
	go relay(upstream, client)
	go relay(client, upstream)
	<-done
}

func (p *lazyTorProxy) close() {
	p.closeOnce.Do(func() {
		close(p.stopCh)
		if p.ln != nil {
			_ = p.ln.Close()
		}
	})
}
