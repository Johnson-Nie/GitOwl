package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"gitowl/internal/gittest"
)

func TestConflictResolvedBannerContinuesMerge(t *testing.T) {
	h := newHarness(t, 1280, 800)
	dir := h.Repo()
	gittest.Write(t, filepath.Join(dir, "f.txt"), "base\n")
	h.Commit(dir, "base")

	h.Git(dir, "checkout", "-b", "topic")
	gittest.Write(t, filepath.Join(dir, "f.txt"), "topic\n")
	h.Commit(dir, "topic")

	h.Git(dir, "checkout", "main")
	gittest.Write(t, filepath.Join(dir, "f.txt"), "main\n")
	h.Commit(dir, "main")

	h.open(dir)
	h.openBranchFolders()
	h.chooseBranchMenu("topic", "Merge topic into main")
	h.click("Merge")
	h.tt.Frame()

	if !h.u.conflict.status.Active() || h.u.conflict.status.Kind != "merge" {
		t.Fatalf("expected active merge conflict, got %+v", h.u.conflict.status)
	}
	h.want("Edit in GitOwl", "Mark resolved", "Abort")

	// Resolve markers and click Mark resolved.
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("resolved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.click("Mark resolved")
	h.tt.Frame()

	// Banner must appear now that no conflicted files remain.
	h.want("All merge conflicts are resolved.", "Continue", "Abort")
	h.click("Continue")
	h.tt.Frame()

	if h.u.conflict.status.Active() {
		t.Fatalf("expected merge conflict cleared after continue, got %+v", h.u.conflict.status)
	}
}

func TestConflictUseTheirsResolvesMerge(t *testing.T) {
	h := newHarness(t, 1280, 800)
	dir := h.Repo()
	gittest.Write(t, filepath.Join(dir, "f.txt"), "base\n")
	h.Commit(dir, "base")

	h.Git(dir, "checkout", "-b", "topic")
	gittest.Write(t, filepath.Join(dir, "f.txt"), "topic\n")
	h.Commit(dir, "topic")

	h.Git(dir, "checkout", "main")
	gittest.Write(t, filepath.Join(dir, "f.txt"), "main\n")
	h.Commit(dir, "main")

	h.open(dir)
	h.openBranchFolders()
	h.chooseBranchMenu("topic", "Merge topic into main")
	h.click("Merge")
	h.tt.Frame()

	h.want("Use Ours", "Use Theirs", "Mark resolved", "Abort")
	h.click("Use Theirs")
	h.tt.Frame()

	data, err := os.ReadFile(filepath.Join(dir, "f.txt"))
	if err != nil || string(data) != "topic\n" {
		t.Fatalf("got %q err=%v, want topic", data, err)
	}
	h.want("All merge conflicts are resolved.", "Continue")
	h.click("Continue")
	h.tt.Frame()
	if h.u.conflict.status.Active() {
		t.Fatalf("expected merge conflict cleared after continue, got %+v", h.u.conflict.status)
	}
}
