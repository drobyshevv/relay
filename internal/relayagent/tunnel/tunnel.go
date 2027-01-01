package tunnel

import (
	"errors"
	"net"
	"sync"
	"time"

	"github.com/drobyshevv/relay/internal/protocol"
)

var ErrQueueFull = errors.New("tunnel outgoing queue is full")

type Tunnel struct {
	wg        sync.WaitGroup
	done      chan struct{}
	closeOnce sync.Once

	conn           net.Conn
	incomingFrames chan protocol.Frame
	outgoingFrames chan protocol.Frame
}

func NewTunnel(conn net.Conn) *Tunnel {
	t := Tunnel{
		done:           make(chan struct{}),
		conn:           conn,
		incomingFrames: make(chan protocol.Frame, 1),
		outgoingFrames: make(chan protocol.Frame, 1),
	}
	return &t
}

func (t *Tunnel) Run() error {
	t.wg.Add(2)

	errCh := make(chan error, 2)

	go func() {
		defer t.wg.Done()
		errCh <- t.reader()
	}()

	go func() {
		defer t.wg.Done()
		errCh <- t.writer()
	}()

	firstErr := <-errCh

	t.stop()

	secondErr := <-errCh

	if firstErr != nil && !errors.Is(firstErr, net.ErrClosed) {
		return firstErr
	}

	if secondErr != nil && !errors.Is(secondErr, net.ErrClosed) {
		return secondErr
	}

	return nil
}

func (t *Tunnel) Write(frame protocol.Frame) error {
	timer := time.NewTimer(800 * time.Microsecond)
	defer timer.Stop()

	select {
	case t.outgoingFrames <- frame:
		return nil
	case <-timer.C:
		return ErrQueueFull
	case <-t.done:
		return net.ErrClosed
	}
}

func (t *Tunnel) IncomingFrames() <-chan protocol.Frame {
	return t.incomingFrames
}

func (t *Tunnel) Close() {
	t.stop()
	t.wg.Wait()
}

func (t *Tunnel) stop() {
	t.closeOnce.Do(func() {
		close(t.done)
		t.conn.Close()
	})
}
