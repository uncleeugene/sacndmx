package hardware

import (
	"sync"
	"time"
)

// loop is a sending loop that can be stopped from another goroutine,
// which then waits until it has returned: a frame being written is
// finished before the device is closed under it.
type loop struct {
	stop chan struct{} // closed to stop the loop
	done chan struct{} // closed once the loop has returned

	mu      sync.Mutex // guards running and closing stop
	running bool
	once    sync.Once
}

func newLoop() *loop {
	return &loop{stop: make(chan struct{}), done: make(chan struct{})}
}

// run calls frame, then again every period, until halt. It returns at
// once if halt came first.
func (l *loop) run(period time.Duration, frame func()) {
	l.mu.Lock()
	select {
	case <-l.stop:
		l.mu.Unlock()
		return
	default:
	}
	l.running = true
	l.mu.Unlock()
	defer close(l.done)

	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for {
		frame()
		select {
		case <-ticker.C:
		case <-l.stop:
			return
		}
	}
}

// halt stops run and waits for it to return, if it was running. Calls
// after the first return at once.
func (l *loop) halt() {
	l.once.Do(func() {
		l.mu.Lock()
		close(l.stop)
		running := l.running
		l.mu.Unlock()
		if running {
			<-l.done
		}
	})
}
