package dockerops

import (
	"context"
	"io"
	"log"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
)

type fakeClient struct {
	containers []container.Summary
	stopped    []string
}

func (f *fakeClient) ContainerList(context.Context, container.ListOptions) ([]container.Summary, error) {
	return f.containers, nil
}

func (f *fakeClient) ContainerStop(_ context.Context, containerID string, _ container.StopOptions) error {
	f.stopped = append(f.stopped, containerID)
	return nil
}

func TestFilterTargetsSkipsIgnoreLabel(t *testing.T) {
	t.Parallel()

	targets := FilterTargets([]container.Summary{
		{ID: "one", Image: "redis:7", Names: []string{"/redis"}, Labels: map[string]string{}},
		{ID: "two", Image: "nginx:latest", Names: []string{"/nginx"}, Labels: map[string]string{IgnoreLabel: "true"}},
		{ID: "three", Image: "postgres:16", Names: []string{"/postgres"}, Labels: map[string]string{IgnoreLabel: "TRUE"}},
	})

	if len(targets) != 1 {
		t.Fatalf("expected one target after ignore filtering, got %d", len(targets))
	}
	if targets[0].ID != "one" {
		t.Fatalf("expected container one to remain, got %+v", targets[0])
	}
}

func TestStopRunningContainersHonorsDryRunAndIgnoreLabel(t *testing.T) {
	t.Parallel()

	client := &fakeClient{
		containers: []container.Summary{
			{ID: "one", Image: "redis:7", Names: []string{"/redis"}},
			{ID: "two", Image: "nginx:latest", Names: []string{"/nginx"}, Labels: map[string]string{IgnoreLabel: "true"}},
		},
	}

	guardian := NewWithClient(client, log.New(io.Discard, "", 0), true, 5*time.Second)
	if err := guardian.StopRunningContainers(context.Background()); err != nil {
		t.Fatalf("stop running containers failed: %v", err)
	}
	if len(client.stopped) != 0 {
		t.Fatalf("dry-run should not stop containers, stopped=%v", client.stopped)
	}
}

func TestStopRunningContainersStopsOnlyNonIgnoredContainers(t *testing.T) {
	t.Parallel()

	client := &fakeClient{
		containers: []container.Summary{
			{ID: "one", Image: "redis:7", Names: []string{"/redis"}},
			{ID: "two", Image: "nginx:latest", Names: []string{"/nginx"}, Labels: map[string]string{IgnoreLabel: "true"}},
			{ID: "three", Image: "postgres:16", Names: []string{"/postgres"}},
		},
	}

	guardian := NewWithClient(client, log.New(io.Discard, "", 0), false, 5*time.Second)
	if err := guardian.StopRunningContainers(context.Background()); err != nil {
		t.Fatalf("stop running containers failed: %v", err)
	}
	if len(client.stopped) != 2 {
		t.Fatalf("expected two stopped containers, got %d", len(client.stopped))
	}
}
