//go:build darwin

package notify

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Notifier interface {
	Notify(ctx context.Context, title, message string) error
}

type TerminalNotifier struct {
	path string
}

func NewTerminalNotifier() (*TerminalNotifier, error) {
	if override := os.Getenv("DOCKER_GUARDIAN_NOTIFIER"); override != "" {
		return &TerminalNotifier{path: override}, nil
	}

	executable, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("resolve executable path: %w", err)
	}

	return &TerminalNotifier{path: filepath.Join(filepath.Dir(executable), "bin", "terminal-notifier")}, nil
}

func (n *TerminalNotifier) Notify(ctx context.Context, title, message string) error {
	cmd := exec.CommandContext(ctx, n.path, "-title", title, "-message", message, "-sender", "com.apple.Terminal")
	return cmd.Run()
}
