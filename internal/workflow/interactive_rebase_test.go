package workflow

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestInteractiveRebaseDropAndFixup(t *testing.T) {
	e := newEnv(t)
	dir := e.repo()
	write(t, filepath.Join(dir, "base.txt"), "base\n")
	e.commit(dir, "Base")
	base := strings.TrimSpace(e.git(dir, "rev-parse", "HEAD"))
	write(t, filepath.Join(dir, "one.txt"), "one\n")
	e.commit(dir, "One")
	write(t, filepath.Join(dir, "two.txt"), "two\n")
	e.commit(dir, "Two")
	write(t, filepath.Join(dir, "three.txt"), "three\n")
	e.commit(dir, "Three")

	repo, _ := e.open(dir)
	steps, err := repo.RebasePlan(context.Background(), base)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 || steps[0].Subject != "One" || steps[1].Subject != "Two" || steps[2].Subject != "Three" {
		t.Fatalf("unexpected plan: %+v", steps)
	}
	steps[1].Action = RebaseDrop
	steps[2].Action = RebaseFixup

	if _, err := repo.InteractiveRebase(context.Background(), base, steps); err != nil {
		t.Fatalf("interactive rebase: %v", err)
	}
	log := strings.TrimSpace(e.git(dir, "log", "--format=%s", base+"..HEAD"))
	if log != "One" {
		t.Fatalf("expected only commit One after drop+fixup, got %q", log)
	}
}
