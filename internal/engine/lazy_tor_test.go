package engine

import (
	"bytes"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLazyTorWakesOnceAndRelaysPayload(t *testing.T) {
	var wakeCalls atomic.Int32
	var mu sync.Mutex
	torUp := false

	p := newLazyTorProxy(
		func() (int, error) {
			mu.Lock()
			defer mu.Unlock()
			if !torUp {
				wakeCalls.Add(1)
				time.Sleep(15 * time.Millisecond)
				torUp = true
			}
			return 19055, nil
		},
		func() {
			mu.Lock()
			torUp = false
			mu.Unlock()
		},
		time.Minute,
	)

	// Wire dialTarget to an in-memory echo pipe (avoids loopback socket restrictions in sandbox).
	p.dialTarget = func(port int) (net.Conn, error) {
		if port != 19055 {
			t.Fatalf("unexpected port: %d", port)
		}
		serverEnd, clientEnd := net.Pipe()
		go func() {
			defer serverEnd.Close()
			_, _ = io.Copy(serverEnd, serverEnd)
		}()
		return clientEnd, nil
	}

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			appEnd, proxyEnd := net.Pipe()
			go p.handleConn(proxyEnd)

			want := []byte("hello-tor-lazy")
			if _, err := appEnd.Write(want); err != nil {
				t.Errorf("write failed: %v", err)
				_ = appEnd.Close()
				return
			}
			buf := make([]byte, len(want))
			if _, err := io.ReadFull(appEnd, buf); err != nil {
				t.Errorf("read failed: %v", err)
				_ = appEnd.Close()
				return
			}
			if !bytes.Equal(buf, want) {
				t.Errorf("got %q, want %q", buf, want)
			}
			_ = appEnd.Close()
		}()
	}
	wg.Wait()

	if got := wakeCalls.Load(); got != 1 {
		t.Fatalf("expected ensureTor to wake once across concurrent streams, got %d", got)
	}
}

func TestLazyTorIdleSleepsAndWakesAgain(t *testing.T) {
	var wakes, sleeps atomic.Int32
	torUp := false
	p := newLazyTorProxy(
		func() (int, error) {
			if !torUp {
				wakes.Add(1)
				torUp = true
			}
			return 19055, nil
		},
		func() {
			if torUp {
				sleeps.Add(1)
				torUp = false
			}
		},
		50*time.Millisecond,
	)
	p.dialTarget = func(int) (net.Conn, error) {
		a, b := net.Pipe()
		go func() {
			defer a.Close()
			_, _ = io.Copy(io.Discard, a)
		}()
		return b, nil
	}

	// 1. First connection wakes Tor
	c1, s1 := net.Pipe()
	done1 := make(chan struct{})
	go func() {
		p.handleConn(s1)
		close(done1)
	}()
	_, _ = c1.Write([]byte("x"))
	// While active, checkIdle must NOT sleep Tor
	p.checkIdle(time.Now().Add(time.Hour))
	if sleeps.Load() != 0 {
		t.Fatalf("must not sleep while active connection is open")
	}
	_ = c1.Close()
	<-done1

	// 2. After closing and passing idleTimeout, checkIdle sleeps Tor
	p.checkIdle(time.Now().Add(100 * time.Millisecond))
	if sleeps.Load() != 1 || wakes.Load() != 1 {
		t.Fatalf("expected 1 sleep and 1 wake, got sleeps=%d wakes=%d", sleeps.Load(), wakes.Load())
	}

	// 3. New connection after sleep wakes Tor a second time
	c2, s2 := net.Pipe()
	done2 := make(chan struct{})
	go func() {
		p.handleConn(s2)
		close(done2)
	}()
	_, _ = c2.Write([]byte("y"))
	_ = c2.Close()
	<-done2
	if wakes.Load() != 2 {
		t.Fatalf("expected second wake after idle sleep, got %d", wakes.Load())
	}
}
