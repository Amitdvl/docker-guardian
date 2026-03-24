package dockerops

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

const IgnoreLabel = "guardian.ignore"

type ContainerAPI interface {
	ContainerList(ctx context.Context, options container.ListOptions) ([]container.Summary, error)
	ContainerStop(ctx context.Context, containerID string, options container.StopOptions) error
}

type Target struct {
	ID    string
	Name  string
	Image string
}

type Guardian struct {
	client  ContainerAPI
	logger  *log.Logger
	dryRun  bool
	timeout time.Duration
}

func New(logger *log.Logger, dryRun bool, timeout time.Duration) (*Guardian, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	return NewWithClient(cli, logger, dryRun, timeout), nil
}

func NewWithClient(api ContainerAPI, logger *log.Logger, dryRun bool, timeout time.Duration) *Guardian {
	return &Guardian{
		client:  api,
		logger:  logger,
		dryRun:  dryRun,
		timeout: timeout,
	}
}

func FilterTargets(containers []container.Summary) []Target {
	targets := make([]Target, 0, len(containers))
	for _, item := range containers {
		if value, ok := item.Labels[IgnoreLabel]; ok && strings.EqualFold(value, "true") {
			continue
		}

		targets = append(targets, Target{
			ID:    item.ID,
			Name:  containerName(item.Names),
			Image: item.Image,
		})
	}
	return targets
}

func (g *Guardian) StopRunningContainers(ctx context.Context) error {
	containers, err := g.client.ContainerList(ctx, container.ListOptions{All: false})
	if err != nil {
		return fmt.Errorf("list running containers: %w", err)
	}

	targets := FilterTargets(containers)
	if len(targets) == 0 {
		g.logger.Printf("no running containers require action")
		return nil
	}

	g.logger.Printf("stopping %d running containers", len(targets))

	var wg sync.WaitGroup
	errCh := make(chan error, len(targets))

	for _, target := range targets {
		target := target
		wg.Add(1)
		go func() {
			defer wg.Done()

			if g.dryRun {
				g.logger.Printf("[dry-run] would stop container=%s image=%s id=%s", target.Name, target.Image, shortID(target.ID))
				return
			}

			timeoutSeconds := int(g.timeout / time.Second)
			if timeoutSeconds <= 0 {
				timeoutSeconds = 5
			}

			stopErr := g.client.ContainerStop(ctx, target.ID, container.StopOptions{Timeout: &timeoutSeconds})
			if stopErr != nil {
				g.logger.Printf("stop failed container=%s image=%s id=%s err=%v", target.Name, target.Image, shortID(target.ID), stopErr)
				errCh <- fmt.Errorf("%s: %w", target.Name, stopErr)
				return
			}

			g.logger.Printf("stopped container=%s image=%s id=%s", target.Name, target.Image, shortID(target.ID))
		}()
	}

	wg.Wait()
	close(errCh)

	var joined error
	for stopErr := range errCh {
		joined = errors.Join(joined, stopErr)
	}
	return joined
}

func containerName(names []string) string {
	if len(names) == 0 {
		return "unknown"
	}
	return strings.TrimPrefix(names[0], "/")
}

func shortID(id string) string {
	if len(id) <= 12 {
		return id
	}
	return id[:12]
}
