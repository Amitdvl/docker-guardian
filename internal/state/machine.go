package state

type State string

const (
	StateNormal     State = "StateNormal"
	StateBreached   State = "StateBreached"
	StateRecovering State = "StateRecovering"
)

const (
	defaultMemoryBreachPercent  = 95.0
	defaultMemoryRecoverPercent = 90.0
	defaultDiskBreachPercent    = 98.0
	defaultDiskRecoverPercent   = 95.0
)

type Thresholds struct {
	MemoryBreachPercent  float64
	MemoryRecoverPercent float64
	DiskBreachPercent    float64
	DiskRecoverPercent   float64
}

func DefaultThresholds() Thresholds {
	return Thresholds{
		MemoryBreachPercent:  defaultMemoryBreachPercent,
		MemoryRecoverPercent: defaultMemoryRecoverPercent,
		DiskBreachPercent:    defaultDiskBreachPercent,
		DiskRecoverPercent:   defaultDiskRecoverPercent,
	}
}

type Metrics struct {
	MemoryPercent float64
	DiskPercent   float64
}

type Actions struct {
	Notify           bool
	StopContainers   bool
	PersistBreach    bool
	ClearPersistence bool
}

func (a Actions) Merge(other Actions) Actions {
	return Actions{
		Notify:           a.Notify || other.Notify,
		StopContainers:   a.StopContainers || other.StopContainers,
		PersistBreach:    a.PersistBreach || other.PersistBreach,
		ClearPersistence: a.ClearPersistence || other.ClearPersistence,
	}
}

type Machine struct {
	thresholds          Thresholds
	state               State
	notifiedThisEpisode bool
	stoppedThisEpisode  bool
}

func NewMachine(thresholds Thresholds, persistedBreach bool) *Machine {
	machine := &Machine{
		thresholds: thresholds,
		state:      StateNormal,
	}

	if persistedBreach {
		machine.state = StateBreached
		machine.notifiedThisEpisode = true
		machine.stoppedThisEpisode = true
	}

	return machine
}

func (m *Machine) State() State {
	return m.state
}

func (m *Machine) SyncStartup(metrics Metrics) Actions {
	actions := m.Process(metrics)
	if m.state == StateRecovering && m.isRecovered(metrics) {
		actions = actions.Merge(m.Process(metrics))
	}
	return actions
}

func (m *Machine) Process(metrics Metrics) Actions {
	breached := m.isBreached(metrics)
	recovered := m.isRecovered(metrics)
	actions := Actions{}

	switch m.state {
	case StateNormal:
		if breached {
			m.state = StateBreached
			if !m.notifiedThisEpisode {
				actions.Notify = true
				m.notifiedThisEpisode = true
			}
			if !m.stoppedThisEpisode {
				actions.StopContainers = true
				m.stoppedThisEpisode = true
			}
			actions.PersistBreach = true
		}
	case StateBreached:
		if recovered {
			m.state = StateRecovering
		}
	case StateRecovering:
		switch {
		case breached:
			m.state = StateBreached
		case recovered:
			m.state = StateNormal
			m.notifiedThisEpisode = false
			m.stoppedThisEpisode = false
			actions.ClearPersistence = true
		}
	}

	return actions
}

func (m *Machine) isBreached(metrics Metrics) bool {
	return metrics.MemoryPercent >= m.thresholds.MemoryBreachPercent || metrics.DiskPercent >= m.thresholds.DiskBreachPercent
}

func (m *Machine) isRecovered(metrics Metrics) bool {
	return metrics.MemoryPercent < m.thresholds.MemoryRecoverPercent && metrics.DiskPercent < m.thresholds.DiskRecoverPercent
}
