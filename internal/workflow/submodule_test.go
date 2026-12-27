package workflow

import (
	"context"
	"testing"
)

func TestSubmodulesEmptyRepo(t *testing.T) {
	e := newEnv(t)
	dir := e.repo()
	r, _ := e.open(dir)

	subs, err := r.Submodules(context.Background())
	if err != nil {
		t.Fatalf("Submodules: %v", err)
	}
	if len(subs) != 0 {
		t.Fatalf("got %d submodules, want 0", len(subs))
	}
}
