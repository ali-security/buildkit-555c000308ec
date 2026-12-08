package containerdexecutor

import (
	"context"
	"strings"
	"testing"

	"github.com/containerd/containerd"
	"github.com/moby/buildkit/executor"
	gatewayapi "github.com/moby/buildkit/frontend/gateway/pb"
)

func TestContainerdUnknownExitStatus(t *testing.T) {
	// There are assumptions in the containerd executor that the UnknownExitStatus
	// used in errdefs.ExitError matches the variable in the containerd package.
	if containerd.UnknownExitStatus != gatewayapi.UnknownExitStatus {
		t.Fatalf("containerd.UnknownExitStatus != errdefs.UnknownExitStatus")
	}
}

func TestContainerdRunInvalidContainerID(t *testing.T) {
	w := &containerdExecutor{
		root:    t.TempDir(),
		running: make(map[string]*containerState),
	}

	for _, id := range []string{"..", "../escape", "../../escape", "a/b", `a\b`, "abc-123"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		if err == nil || !strings.Contains(err.Error(), "invalid container id") {
			t.Fatalf("expected invalid container id error for %q, got %v", id, err)
		}
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.running) != 0 {
		t.Fatalf("expected no running containers, got %d", len(w.running))
	}
}
