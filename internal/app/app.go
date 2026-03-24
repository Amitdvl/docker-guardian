//go:build darwin

package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"docker-guardian/internal/dockerops"
	"docker-guardian/internal/logging"
	"docker-guardian/internal/monitor"
	"docker-guardian/internal/notify"
	"docker-guardian/internal/persist"
	"docker-guardian/internal/state"
	"github.com/getlantern/systray"
)

const (
	breachStatePath = "/tmp/docker-guardian.state"
	stopTimeout     = 5 * time.Second
)

type App struct {
	ctx      context.Context
	cancel   context.CancelFunc
	logger   *log.Logger
	logFile  *os.File
	menu     *menuBar
	watcher  *monitor.Watcher
	store    *persist.Store
	machine  *state.Machine
	docker   *dockerops.Guardian
	notifier notify.Notifier
	metrics  state.Metrics
	enabled  bool
}

func New(parent context.Context) (*App, error) {
	logger, logFile, err := logging.NewLogger()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(parent)

	dryRun := getenvBool("DOCKER_GUARDIAN_DRY_RUN")
	logger.Printf("starting docker-guardian dry_run=%t", dryRun)

	store := persist.NewStore(breachStatePath)
	persistedBreach, err := store.Exists()
	if err != nil {
		logFile.Close()
		cancel()
		return nil, fmt.Errorf("load persisted breach state: %w", err)
	}

	notifier, err := notify.NewTerminalNotifier()
	if err != nil {
		logFile.Close()
		cancel()
		return nil, fmt.Errorf("create terminal notifier: %w", err)
	}

	dockerGuardian, err := dockerops.New(logger, dryRun, stopTimeout)
	if err != nil {
		logFile.Close()
		cancel()
		return nil, fmt.Errorf("create docker client: %w", err)
	}

	return &App{
		ctx:      ctx,
		cancel:   cancel,
		logger:   logger,
		logFile:  logFile,
		menu:     newMenuBar(),
		watcher:  monitor.NewWatcher(),
		store:    store,
		machine:  state.NewMachine(state.DefaultThresholds(), persistedBreach),
		docker:   dockerGuardian,
		notifier: notifier,
		enabled:  true,
	}, nil
}

func (a *App) Run() {
	systray.Run(a.onReady, a.onExit)
}

func (a *App) onReady() {
	a.menu.ready()
	go a.run()
}

func (a *App) onExit() {
	a.cancel()
	if a.logFile != nil {
		_ = a.logFile.Close()
	}
	a.menu.onExit()
}

func (a *App) run() {
	defer func() {
		if a.logFile != nil {
			_ = a.logFile.Sync()
		}
	}()

	initial, err := readAllMetrics()
	if err != nil {
		a.logger.Printf("initial metrics read failed: %v", err)
	} else {
		a.metrics = initial
		a.menu.setState(a.machine.State(), a.metrics)
		actions := a.machine.SyncStartup(initial)
		a.applyActions(actions, "startup", initial)
		a.menu.setState(a.machine.State(), a.metrics)
	}
	a.menu.setMonitoring(a.enabled)

	events := make(chan monitor.Event, 32)
	go func() {
		if err := a.watcher.Run(a.ctx, events); err != nil {
			a.logger.Printf("monitor watcher stopped: %v", err)
		}
	}()

	for {
		select {
		case <-a.ctx.Done():
			return
		case menuEvent := <-a.menu.events:
			a.handleMenuEvent(menuEvent)
		case event := <-events:
			if !a.enabled {
				continue
			}
			a.handleMonitorEvent(event)
		}
	}
}

func (a *App) handleMenuEvent(event menuEvent) {
	switch event {
	case menuToggleMonitoring:
		a.enabled = !a.enabled
		a.menu.setMonitoring(a.enabled)
		a.logger.Printf("monitoring enabled=%t", a.enabled)
		if a.enabled {
			metrics, err := readAllMetrics()
			if err != nil {
				a.logger.Printf("refresh metrics after enable failed: %v", err)
				return
			}
			a.metrics = metrics
			a.applyActions(a.machine.Process(metrics), "manual-enable", metrics)
			a.menu.setState(a.machine.State(), a.metrics)
		}
	}
}

func (a *App) handleMonitorEvent(event monitor.Event) {
	switch event.Kind {
	case monitor.EventMemory:
		memoryPercent, err := monitor.ReadMemoryUsagePercent()
		if err != nil {
			a.logger.Printf("memory probe failed: %v", err)
			return
		}
		a.metrics.MemoryPercent = memoryPercent
	case monitor.EventDisk:
		diskPercent, err := monitor.ReadRootDiskUsagePercent()
		if err != nil {
			a.logger.Printf("disk probe failed: %v", err)
			return
		}
		a.metrics.DiskPercent = diskPercent
	default:
		return
	}

	a.logger.Printf("event=%s ram=%.1f%% disk=%.1f%% state=%s", event.Kind, a.metrics.MemoryPercent, a.metrics.DiskPercent, a.machine.State())
	a.applyActions(a.machine.Process(a.metrics), string(event.Kind), a.metrics)
	a.menu.setState(a.machine.State(), a.metrics)
}

func (a *App) applyActions(actions state.Actions, source string, metrics state.Metrics) {
	if actions.PersistBreach {
		if err := a.store.MarkBreached(); err != nil {
			a.logger.Printf("persist breach state failed: %v", err)
		}
	}

	if actions.Notify {
		message := fmt.Sprintf("Threshold breached via %s: RAM %.1f%%, Disk %.1f%%. Stopping running Docker containers.", source, metrics.MemoryPercent, metrics.DiskPercent)
		if err := a.notifier.Notify(a.ctx, "docker-guardian", message); err != nil {
			a.logger.Printf("notification failed: %v", err)
		} else {
			a.logger.Printf("sent breach notification")
		}
	}

	if actions.StopContainers {
		if err := a.docker.StopRunningContainers(a.ctx); err != nil {
			a.logger.Printf("docker stop encountered errors: %v", err)
		}
	}

	if actions.ClearPersistence {
		if err := a.store.Clear(); err != nil {
			a.logger.Printf("clear breach state failed: %v", err)
		} else {
			a.logger.Printf("cleared persisted breach state")
		}
	}
}

func readAllMetrics() (state.Metrics, error) {
	memoryPercent, err := monitor.ReadMemoryUsagePercent()
	if err != nil {
		return state.Metrics{}, err
	}

	diskPercent, err := monitor.ReadRootDiskUsagePercent()
	if err != nil {
		return state.Metrics{}, err
	}

	return state.Metrics{
		MemoryPercent: memoryPercent,
		DiskPercent:   diskPercent,
	}, nil
}

func getenvBool(key string) bool {
	value := os.Getenv(key)
	if value == "" {
		return false
	}
	parsed, err := strconv.ParseBool(value)
	return err == nil && parsed
}
