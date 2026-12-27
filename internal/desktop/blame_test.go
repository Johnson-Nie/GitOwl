package desktop

import (
	"path/filepath"
	"testing"

	"gitowl/internal/gittest"
	"gitowl/internal/workflow"
)

func TestChromeBlameAndFileHistory(t *testing.T) {
	h, dir := chromeRepo(t, 1280, 800)
	gittest.Write(t, filepath.Join(dir, "a.txt"), "alpha\n")
	h.Commit(dir, "Add alpha")
	gittest.Write(t, filepath.Join(dir, "a.txt"), "alpha\nbeta\n")
	h.u.Refresh()
	h.tt.Frame()
	h.selectFile(workflow.Unstaged, "a.txt")

	h.u.openBlame("a.txt")
	h.tt.Frame()
	h.want("Blame: a.txt", "alpha", "beta")
	h.click("Close")
	if h.u.blame.open {
		t.Fatal("blame dialog stayed open")
	}

	h.u.showFileHistory("a.txt")
	h.tt.Frame()
	if h.u.middleTab != 2 || h.u.hist.field != workflow.FieldPath || h.u.hist.text != "a.txt" {
		t.Fatalf("file history state: tab=%d field=%v text=%q", h.u.middleTab, h.u.hist.field, h.u.hist.text)
	}
	h.want("Add alpha")
}
