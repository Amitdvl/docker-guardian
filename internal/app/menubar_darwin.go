//go:build darwin

package app

import (
	"fmt"

	"docker-guardian/internal/state"
	"github.com/getlantern/systray"
)

type menuEvent string

const menuToggleMonitoring menuEvent = "toggle-monitoring"

type menuBar struct {
	events     chan menuEvent
	monitoring *systray.MenuItem
	state      *systray.MenuItem
	toggle     *systray.MenuItem
}

func newMenuBar() *menuBar {
	return &menuBar{events: make(chan menuEvent, 8)}
}

func (m *menuBar) ready() {
	systray.SetTitle("DG")
	systray.SetTooltip("docker-guardian")

	m.monitoring = systray.AddMenuItem("Monitoring: enabled", "")
	m.monitoring.Disable()
	m.state = systray.AddMenuItem("State: StateNormal", "")
	m.state.Disable()
	systray.AddSeparator()
	m.toggle = systray.AddMenuItem("Disable monitoring", "")

	go func() {
		for range m.toggle.ClickedCh {
			m.events <- menuToggleMonitoring
		}
	}()
}

func (m *menuBar) onExit() {}

func (m *menuBar) setMonitoring(enabled bool) {
	if enabled {
		m.monitoring.SetTitle("Monitoring: enabled")
		m.toggle.SetTitle("Disable monitoring")
		return
	}
	m.monitoring.SetTitle("Monitoring: disabled")
	m.toggle.SetTitle("Enable monitoring")
}

func (m *menuBar) setState(current state.State, metrics state.Metrics) {
	m.state.SetTitle(fmt.Sprintf("State: %s (RAM %.1f%%, Disk %.1f%%)", current, metrics.MemoryPercent, metrics.DiskPercent))
}
