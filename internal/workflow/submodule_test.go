package workflow

import (
	"context"
	"path/filepath"
	"testing"

	"gitowl/internal/gittest"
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

func TestSubmodulesStatusStates(t *testing.T) {
	e := newEnv(t)
	child := e.repo()
	gittest.Write(t, filepath.Join(child, "lib.txt"), "v1\n")
	e.Commit(child, "child v1")

	parent := e.repo()
	e.Git(parent, "-c", "protocol.file.allow=always", "submodule", "add", child, "deps/child")
	e.Commit(parent, "add child")

	r, _ := e.open(parent)

	subs, err := r.Submodules(context.Background())
	if err != nil {
		t.Fatalf("Submodules clean: %v", err)
	}
	if len(subs) != 1 || subs[0].Path != "deps/child" || subs[0].Uninitialized || subs[0].Modified || subs[0].Conflict {
		t.Fatalf("unexpected clean submodule: %+v", subs)
	}

	// Advance submodule checkout -> Modified ('+').
	smDir := filepath.Join(parent, "deps/child")
	gittest.Write(t, filepath.Join(smDir, "lib.txt"), "v2\n")
	e.Commit(smDir, "child v2")
	subs, err = r.Submodules(context.Background())
	if err != nil {
		t.Fatalf("Submodules modified: %v", err)
	}
	if len(subs) != 1 || !subs[0].Modified {
		t.Fatalf("expected modified submodule, got %+v", subs)
	}

	// Deinit -> Uninitialized ('-').
	e.Git(parent, "submodule", "deinit", "-f", "deps/child")
	subs, err = r.Submodules(context.Background())
	if err != nil {
		t.Fatalf("Submodules uninitialized: %v", err)
	}
	if len(subs) != 1 || !subs[0].Uninitialized {
		t.Fatalf("expected uninitialized submodule, got %+v", subs)
	}
}
