package hardware

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestLoopHaltWaitsForFrame(t *testing.T) {
	l := newLoop()
	var frames, inFrame atomic.Int32
	started := make(chan struct{}, 1)
	go l.run(time.Millisecond, func() {
		inFrame.Store(1)
		select {
		case started <- struct{}{}:
		default:
		}
		time.Sleep(20 * time.Millisecond)
		frames.Add(1)
		inFrame.Store(0)
	})
	<-started
	l.halt()
	if inFrame.Load() != 0 {
		t.Error("halt returned while a frame was being sent")
	}
	n := frames.Load()
	time.Sleep(30 * time.Millisecond)
	if frames.Load() != n {
		t.Error("frames sent after halt")
	}
}

func TestLoopHaltBeforeRun(t *testing.T) {
	l := newLoop()
	l.halt()
	returned := make(chan struct{})
	go func() {
		l.run(time.Millisecond, func() { t.Error("frame sent after halt") })
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("run did not return after halt")
	}
}

func TestLoopHaltTwice(t *testing.T) {
	l := newLoop()
	go l.run(time.Millisecond, func() {})
	time.Sleep(5 * time.Millisecond)
	l.halt()
	l.halt() // must not panic or block
}

func TestCloseBeforeConnect(t *testing.T) {
	u := &UART{loop: newLoop()}
	if err := u.Close(); err != nil {
		t.Error(err)
	}
	if err := u.Close(); err != nil {
		t.Error(err)
	}
	e := &EnttecOpenDMX{loop: newLoop()}
	if err := e.Close(); err != nil {
		t.Error(err)
	}
}
