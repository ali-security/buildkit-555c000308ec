//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moby/buildkit/executor"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")
	if err := os.Mkdir(root, 0o711); err != nil {
		t.Fatal(err)
	}

	w := &runcExecutor{
		root:    root,
		running: make(map[string]chan error),
	}

	for _, id := range []string{"..", "../escape", "../../escape", "a/b", "abc-123"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		if err == nil || !strings.Contains(err.Error(), "invalid container id") {
			t.Fatalf("expected invalid container id error for %q, got %v", id, err)
		}
	}

	if _, err := os.Lstat(filepath.Join(root, "..", "escape")); !os.IsNotExist(err) {
		t.Fatalf("expected no bundle directory outside of executor root, got %v", err)
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.running) != 0 {
		t.Fatalf("expected no running containers, got %d", len(w.running))
	}
}
