package persist

import (
	"path/filepath"
	"testing"
)

func TestStoreLifecycle(t *testing.T) {
	t.Parallel()

	store := NewStore(filepath.Join(t.TempDir(), "docker-guardian.state"))

	exists, err := store.Exists()
	if err != nil {
		t.Fatalf("exists failed: %v", err)
	}
	if exists {
		t.Fatal("state file should not exist initially")
	}

	if err := store.MarkBreached(); err != nil {
		t.Fatalf("mark breached failed: %v", err)
	}

	exists, err = store.Exists()
	if err != nil {
		t.Fatalf("exists after write failed: %v", err)
	}
	if !exists {
		t.Fatal("state file should exist after mark breached")
	}

	if err := store.Clear(); err != nil {
		t.Fatalf("clear failed: %v", err)
	}

	exists, err = store.Exists()
	if err != nil {
		t.Fatalf("exists after clear failed: %v", err)
	}
	if exists {
		t.Fatal("state file should be removed after clear")
	}
}
