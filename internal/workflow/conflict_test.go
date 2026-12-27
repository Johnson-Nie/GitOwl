package workflow

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"gitowl/internal/gittest"
)

func TestConflictMergeResolveAndContinue(t *testing.T) {
	e := newEnv(t)
	dir := e.repo()
	gittest.Write(t, filepath.Join(dir, "f.txt"), "base\n")
	e.Commit(dir, "base")

	e.Git(dir, "checkout", "-b", "topic")
	gittest.Write(t, filepath.Join(dir, "f.txt"), "topic\n")
	e.Commit(dir, "topic")

	e.Git(dir, "checkout", "main")
	gittest.Write(t, filepath.Join(dir, "f.txt"), "main\n")
	e.Commit(dir, "main")

	repo, _ := e.open(dir)

	if _, err := repo.Merge(context.Background(), "main", "topic"); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	st, err := repo.ConflictState(context.Background())
	if err != nil {
		t.Fatalf("ConflictState: %v", err)
	}
	if st.Kind != ConflictMerge || len(st.Conflicted) != 1 || st.Conflicted[0] != "f.txt" {
		t.Fatalf("unexpected conflict state: %+v", st)
	}

	// Still has markers -> refused with CodeConflictMarkers.
	if _, err := repo.ResolveConflictFile(context.Background(), "f.txt"); err == nil {
		t.Fatal("expected refusal while conflict markers remain")
	} else if CodeOf(err) != CodeConflictMarkers {
		t.Fatalf("expected CodeConflictMarkers, got %v", err)
	}

	// Remove markers, resolve, continue.
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("resolved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ResolveConflictFile(context.Background(), "f.txt"); err != nil {
		t.Fatalf("ResolveConflictFile: %v", err)
	}
	if _, err := repo.ContinueConflict(context.Background()); err != nil {
		t.Fatalf("ContinueConflict: %v", err)
	}
	st, err = repo.ConflictState(context.Background())
	if err != nil {
		t.Fatalf("ConflictState after continue: %v", err)
	}
	if st.Active() {
		t.Fatalf("expected no active conflict after continue, got %+v", st)
	}
}

func TestConflictMergeAbort(t *testing.T) {
	e := newEnv(t)
	dir := e.repo()
	gittest.Write(t, filepath.Join(dir, "f.txt"), "base\n")
	e.Commit(dir, "base")

	e.Git(dir, "checkout", "-b", "topic")
	gittest.Write(t, filepath.Join(dir, "f.txt"), "topic\n")
	e.Commit(dir, "topic")

	e.Git(dir, "checkout", "main")
	gittest.Write(t, filepath.Join(dir, "f.txt"), "main\n")
	e.Commit(dir, "main")

	repo, _ := e.open(dir)

	if _, err := repo.Merge(context.Background(), "main", "topic"); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if _, err := repo.AbortConflict(context.Background()); err != nil {
		t.Fatalf("AbortConflict: %v", err)
	}
	st, err := repo.ConflictState(context.Background())
	if err != nil {
		t.Fatalf("ConflictState after abort: %v", err)
	}
	if st.Active() {
		t.Fatalf("expected no active conflict after abort, got %+v", st)
	}
}

func TestConflictResolveSideOursTheirsAndDelete(t *testing.T) {
	t.Run("theirs", func(t *testing.T) {
		e := newEnv(t)
		dir := e.repo()
		gittest.Write(t, filepath.Join(dir, "f.txt"), "base\n")
		e.Commit(dir, "base")
		e.Git(dir, "checkout", "-b", "topic")
		gittest.Write(t, filepath.Join(dir, "f.txt"), "topic\n")
		e.Commit(dir, "topic")
		e.Git(dir, "checkout", "main")
		gittest.Write(t, filepath.Join(dir, "f.txt"), "main\n")
		e.Commit(dir, "main")

		repo, _ := e.open(dir)
		if _, err := repo.Merge(context.Background(), "main", "topic"); err != nil {
			t.Fatalf("Merge: %v", err)
		}
		if _, err := repo.ResolveConflictSide(context.Background(), "f.txt", ConflictTheirs); err != nil {
			t.Fatalf("ResolveConflictSide theirs: %v", err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "f.txt"))
		if err != nil || string(data) != "topic\n" {
			t.Fatalf("got %q err=%v, want topic", data, err)
		}
		if _, err := repo.ContinueConflict(context.Background()); err != nil {
			t.Fatalf("ContinueConflict: %v", err)
		}
	})

	t.Run("ours_deleted", func(t *testing.T) {
		e := newEnv(t)
		dir := e.repo()
		gittest.Write(t, filepath.Join(dir, "f.txt"), "base\n")
		e.Commit(dir, "base")
		e.Git(dir, "checkout", "-b", "topic")
		gittest.Write(t, filepath.Join(dir, "f.txt"), "topic edit\n")
		e.Commit(dir, "topic")
		e.Git(dir, "checkout", "main")
		e.Git(dir, "rm", "-q", "f.txt")
		e.Commit(dir, "main delete")

		repo, _ := e.open(dir)
		if _, err := repo.Merge(context.Background(), "main", "topic"); err != nil {
			t.Fatalf("Merge: %v", err)
		}
		if _, err := repo.ResolveConflictSide(context.Background(), "f.txt", ConflictOurs); err != nil {
			t.Fatalf("ResolveConflictSide ours (deleted): %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "f.txt")); !os.IsNotExist(err) {
			t.Fatalf("expected f.txt deleted, stat err=%v", err)
		}
		if _, err := repo.ContinueConflict(context.Background()); err != nil {
			t.Fatalf("ContinueConflict: %v", err)
		}
	})
}
