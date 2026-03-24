package logging

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func NewLogger() (*log.Logger, *os.File, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, nil, fmt.Errorf("resolve home directory: %w", err)
	}

	logPath := filepath.Join(home, "Library", "Logs", "docker-guardian.log")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return nil, nil, fmt.Errorf("create log directory: %w", err)
	}

	file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("open log file: %w", err)
	}

	return log.New(file, "", log.LstdFlags|log.Lmicroseconds), file, nil
}
