package state

import "testing"

func TestStateTransitionsWithHysteresis(t *testing.T) {
	t.Parallel()

	machine := NewMachine(DefaultThresholds(), false)

	actions := machine.Process(Metrics{MemoryPercent: 95, DiskPercent: 40})
	if machine.State() != StateBreached {
		t.Fatalf("expected breached state, got %s", machine.State())
	}
	if !actions.Notify || !actions.StopContainers || !actions.PersistBreach {
		t.Fatalf("expected breach actions on first breach, got %+v", actions)
	}

	actions = machine.Process(Metrics{MemoryPercent: 92, DiskPercent: 40})
	if machine.State() != StateBreached {
		t.Fatalf("expected breached state to hold above recover threshold, got %s", machine.State())
	}
	if actions != (Actions{}) {
		t.Fatalf("expected no new actions while still in same breach episode, got %+v", actions)
	}

	actions = machine.Process(Metrics{MemoryPercent: 89, DiskPercent: 94})
	if machine.State() != StateRecovering {
		t.Fatalf("expected recovering state after dropping below recover thresholds, got %s", machine.State())
	}
	if actions != (Actions{}) {
		t.Fatalf("expected no actions on breached -> recovering, got %+v", actions)
	}

	actions = machine.Process(Metrics{MemoryPercent: 89, DiskPercent: 94})
	if machine.State() != StateNormal {
		t.Fatalf("expected normal state after clean recovery confirmation, got %s", machine.State())
	}
	if !actions.ClearPersistence {
		t.Fatalf("expected persistence clear on recovery, got %+v", actions)
	}
}

func TestNotifyAndStopOnlyOncePerEpisode(t *testing.T) {
	t.Parallel()

	machine := NewMachine(DefaultThresholds(), false)

	first := machine.Process(Metrics{MemoryPercent: 96, DiskPercent: 10})
	second := machine.Process(Metrics{MemoryPercent: 97, DiskPercent: 10})
	if !first.Notify || !first.StopContainers {
		t.Fatalf("expected first breach to notify and stop, got %+v", first)
	}
	if second.Notify || second.StopContainers {
		t.Fatalf("expected no repeated actions in same breach episode, got %+v", second)
	}

	machine.Process(Metrics{MemoryPercent: 89, DiskPercent: 10})
	machine.Process(Metrics{MemoryPercent: 89, DiskPercent: 10})

	rearmed := machine.Process(Metrics{MemoryPercent: 96, DiskPercent: 10})
	if !rearmed.Notify || !rearmed.StopContainers {
		t.Fatalf("expected notify and stop after recovery re-arm, got %+v", rearmed)
	}
}

func TestRecoveringRebreachDoesNotRetriggerEpisodeActions(t *testing.T) {
	t.Parallel()

	machine := NewMachine(DefaultThresholds(), false)
	machine.Process(Metrics{MemoryPercent: 96, DiskPercent: 10})
	machine.Process(Metrics{MemoryPercent: 89, DiskPercent: 10})

	actions := machine.Process(Metrics{MemoryPercent: 96, DiskPercent: 10})
	if machine.State() != StateBreached {
		t.Fatalf("expected breached state after re-breach, got %s", machine.State())
	}
	if actions.Notify || actions.StopContainers {
		t.Fatalf("expected no new actions before full recovery, got %+v", actions)
	}
}

func TestPersistedBreachSuppressesStartupActionsAndClearsAfterRecovery(t *testing.T) {
	t.Parallel()

	machine := NewMachine(DefaultThresholds(), true)

	actions := machine.SyncStartup(Metrics{MemoryPercent: 96, DiskPercent: 10})
	if machine.State() != StateBreached {
		t.Fatalf("expected breached state to persist on startup, got %s", machine.State())
	}
	if actions.Notify || actions.StopContainers {
		t.Fatalf("expected no startup re-notify/re-stop during persisted breach, got %+v", actions)
	}

	actions = machine.SyncStartup(Metrics{MemoryPercent: 50, DiskPercent: 40})
	if machine.State() != StateNormal {
		t.Fatalf("expected normal state after clean startup recovery, got %s", machine.State())
	}
	if !actions.ClearPersistence {
		t.Fatalf("expected persisted breach to clear after recovery, got %+v", actions)
	}
}
