//go:build darwin

package monitor

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

type EventKind string

const (
	EventMemory EventKind = "memory"
	EventDisk   EventKind = "disk"
)

type Event struct {
	Kind      EventKind
	Timestamp time.Time
}

type Watcher struct{}

// Darwin exposes NOTE_VM_PRESSURE rather than NOTE_VM_PRESSURE_WARN in x/sys/unix.
const noteVMPressureWarn = unix.NOTE_VM_PRESSURE

func NewWatcher() *Watcher {
	return &Watcher{}
}

func (w *Watcher) Run(ctx context.Context, out chan<- Event) error {
	kq, err := unix.Kqueue()
	if err != nil {
		return fmt.Errorf("create kqueue: %w", err)
	}
	defer unix.Close(kq)

	rootFD, err := unix.Open("/", unix.O_EVTONLY, 0)
	if err != nil {
		return fmt.Errorf("open root vnode: %w", err)
	}
	defer unix.Close(rootFD)

	changes := []unix.Kevent_t{
		{
			Ident:  0,
			Filter: unix.EVFILT_VM,
			Flags:  unix.EV_ADD | unix.EV_ENABLE | unix.EV_CLEAR,
			Fflags: noteVMPressureWarn,
		},
		{
			Ident:  uint64(rootFD),
			Filter: unix.EVFILT_VNODE,
			Flags:  unix.EV_ADD | unix.EV_ENABLE | unix.EV_CLEAR,
			Fflags: unix.NOTE_WRITE,
		},
	}

	if _, err := unix.Kevent(kq, changes, nil, nil); err != nil {
		return fmt.Errorf("register kevents: %w", err)
	}

	go func() {
		<-ctx.Done()
		_ = unix.Close(kq)
	}()

	events := make([]unix.Kevent_t, 8)
	for {
		n, err := unix.Kevent(kq, nil, events, nil)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("wait for kevent: %w", err)
		}

		for i := 0; i < n; i++ {
			switch events[i].Filter {
			case unix.EVFILT_VM:
				select {
				case out <- Event{Kind: EventMemory, Timestamp: time.Now()}:
				case <-ctx.Done():
					return nil
				}
			case unix.EVFILT_VNODE:
				select {
				case out <- Event{Kind: EventDisk, Timestamp: time.Now()}:
				case <-ctx.Done():
					return nil
				}
			}
		}
	}
}
