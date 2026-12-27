package desktop

import (
	"path/filepath"
	"testing"
	"time"

	"gitowl/internal/gittest"
)

// choose opens the select labeled label and picks item in its popup.
func (h *harness) choose(label, item string) {
	h.T.Helper()
	h.click(label)
	h.tt.Advance(time.Second)
	h.tt.Frame()
	if err := h.tt.Click(item); err != nil {
		h.T.Fatalf("choose %q in %q: %v (%q)", item, label, err, h.tt.Texts())
	}
	h.tt.Frame()
}

func TestChromeSearchByPath(t *testing.T) {
	h, dir := chromeRepo(t, 1280, 800)
	gittest.Write(t, filepath.Join(dir, "dir", "target.txt"), "one\n")
	h.Commit(dir, "Touch target")
	gittest.Write(t, filepath.Join(dir, "other.txt"), "two\n")
	h.Commit(dir, "Touch other")
	h.u.Refresh()
	h.tt.Frame()

	h.u.selectNavTab(2)
	h.tt.Frame()
	h.choose("Message", "Path")
	h.click("Search history")
	h.tt.Type("dir/target.txt")
	h.tt.Frame()

	if len(h.u.hist.commits) != 1 || h.u.hist.commits[0].Subject != "Touch target" {
		t.Fatalf("path search got %+v", h.u.hist.commits)
	}
	h.want("Touch target")

	h.u.hist.text = "../outside"
	h.u.applySearch()
	h.tt.Frame()
	h.want(h.u.t("errorInvalidPath"))
}
