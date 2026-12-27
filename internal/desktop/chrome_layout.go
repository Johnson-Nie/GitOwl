package desktop

import (
	"gitowl/internal/desktop/designicons"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"gitowl/internal/prefs"
)

func (u *UI) chromeRailInline() bool {
	return u.repo == nil || u.lay.compact || !u.lay.railHidden
}

// Times the repository rail and the navigation drawer take to slide.
const (
	railSlide     = 200 * time.Millisecond
	drawerSlide   = 200 * time.Millisecond
	composerSlide = 200 * time.Millisecond
)

// chromeRailSlot is the repository rail's place beside the content. Showing or
// hiding the rail slides it over railSlide: the slot's width follows the
// rail's progress, and the rail moves with the slot's edge, clipped to it.
// The slot is always built so its progress persists between frames.
func (u *UI) chromeRailSlot(c *ui.Context, tk kitTokens) {
	target := float32(0)
	if u.chromeRailInline() {
		target = 1
	}
	slot := ui.Row(c).Shrink(0).FillHeight().Clip()
	p := slot.Animate("rail", target, railSlide)
	slot.Width(chromeRailWidth * p)
	if p == 0 {
		return
	}
	slot.Children(func() {
		ui.Row(c).Width(chromeRailWidth).FillHeight().Shrink(0).Translate(-chromeRailWidth*(1-p), 0).Children(func() {
			u.chromeRail(c, tk)
		})
	})
}

// chromeDrawer is the navigation drawer of a compact window. Opening it slides
// the nav column in from the rail's edge over a scrim of the content; closing
// slides it back out over drawerSlide. The drawer is always built, zero wide
// while shut, so its progress persists; the scrim is built only while the
// drawer shows, so a shut drawer takes no clicks.
func (u *UI) chromeDrawer(c *ui.Context, tk kitTokens) {
	target := float32(0)
	if u.lay.drawerOpen {
		target = 1
	}
	if u.chrome.drawerP > 0 {
		scrim := ui.Box(c).Absolute().Top(0).Left(chromeRailWidth).Right(0).Bottom(0).
			Background(ui.RGBA(0, 0, 0, .25*u.chrome.drawerP))
		scrim.OnClick(func() { u.lay.drawerOpen = false })
	}
	sheet := ui.Row(c).Absolute().Top(chromeToolbarHeight).Left(chromeRailWidth).Bottom(0).
		Clip().Shadow(0, 0, 24, 0, ui.RGBA(0, 0, 0, .25))
	p := sheet.Animate("drawer", target, drawerSlide)
	u.chrome.drawerP = p
	sheet.Width(u.chromeNavW() * p)
	if p == 0 {
		return
	}
	sheet.Children(func() {
		ui.Column(c).Width(u.chromeNavW()).FillHeight().Shrink(0).Background(tk.nav).
			Translate(-u.chromeNavW()*(1-p), 0).Children(func() {
			u.chromeNav(c, tk)
		})
	})
}

// chromeNavInline reports whether the navigation column sits beside the
// content. A wide window with a repository open always shows it.
func (u *UI) chromeNavInline() bool {
	return u.repo != nil && !u.lay.compact
}

// chromeNavW is the navigation column's width: chromeNavWidth until its grip
// moves it.
func (u *UI) chromeNavW() float32 {
	if u.chrome.navWidth > 0 {
		return u.chrome.navWidth
	}
	return chromeNavWidth
}

// chromeNavGrip is the handle on the navigation column's right edge. Dragging
// it right widens the column and dragging left narrows it, within
// chromeNavMinWidth and chromeNavMaxWidth.
func (u *UI) chromeNavGrip(c *ui.Context, tk kitTokens) {
	grip := ui.Box(c).Width(6).FillHeight().Shrink(0).Cursor(ui.CursorResizeEW)
	if grip.Hovered() {
		grip.Background(tk.border)
	}
	dx, _, held := grip.Dragged()
	if held && dx != 0 {
		u.chrome.navWidth = min(max(u.chromeNavW()+dx, chromeNavMinWidth), chromeNavMaxWidth)
	}
}

func (u *UI) chromeNavShowing() bool {
	if u.repo == nil {
		return false
	}
	if u.lay.compact {
		return u.lay.drawerOpen
	}
	return !u.prefs.NavHidden
}

// navCollapsed reports whether the wide window's navigation column is
// folded to its icon strip. The compact window's drawer ignores it.
func (u *UI) navCollapsed() bool {
	return u.chromeNavInline() && u.prefs.NavHidden
}

// toggleNav folds or unfolds the navigation column, and remembers it.
func (u *UI) toggleNav() {
	u.setNavHidden(!u.prefs.NavHidden)
}

func (u *UI) chromeNav(c *ui.Context, tk kitTokens) {
	ui.Column(c).Width(u.chromeNavW()).FillHeight().Shrink(0).
		Background(tk.nav).Border(1, tk.border).BorderWidth(0, 1, 0, 0).Padding(10, 8).Children(func() {
		u.chromeNotice(c, tk)
		ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				u.chromeNavItem(c, tk, designicons.Changes(), u.t("chromeCurrentChanges"), u.middleTab == 0, 0)
			})
			u.chromeNavCollapse(c, tk)
		})
		u.chromeNavItem(c, tk, designicons.Commits(), u.t("chromeAllCommits"), u.middleTab == 1, 1)
		u.chromeNavItem(c, tk, designicons.Search(), u.t("chromeSearch"), u.middleTab == 2, 2)
		// The tree scrolls on its own so a long branch or tag list never
		// pushes the filter off the bottom or clips the rows.
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
			u.chromeNavTree(c, tk)
		})
		u.chromeNavFilter(c, tk)
	})
}

// chromeNavCollapse is the chevron at the head of the navigation column that
// folds it into the icon strip. A compact window's drawer has the whole
// column already, so it draws none.
func (u *UI) chromeNavCollapse(c *ui.Context, tk kitTokens) {
	if !u.chromeNavInline() {
		return
	}
	label := u.t("navCollapse")
	b := ui.ButtonBase(c).Size(24, 24).Radius(6).Shrink(0).Label(label)
	b.Tooltip(label)
	b.Children(func() {
		ui.Icon(c, designicons.ChevronRight()).Size(14, 14).TextColor(tk.muted).Rotate(180)
	})
	u.chromeMarkFocus(b)
	if b.Clicked() {
		u.toggleNav()
	}
}

// chromeNavStrip is the navigation column folded to icons: expand at the
// top, the three mode tabs, and a branch row that unfolds the column again so
// the tree can be used.
func (u *UI) chromeNavStrip(c *ui.Context, tk kitTokens) {
	ui.Column(c).Width(chromeNavStripWidth).FillHeight().Shrink(0).
		Background(tk.nav).Border(1, tk.border).BorderWidth(0, 1, 0, 0).Padding(10, 8).Gap(4).Children(func() {
		u.chromeNavIcon(c, tk, designicons.ChevronRight(), u.t("navExpand"), func() { u.setNavHidden(false) }, false)
		u.chromeNavIcon(c, tk, designicons.Changes(), u.t("chromeCurrentChanges"), func() { u.selectNavTab(0) }, u.middleTab == 0)
		u.chromeNavIcon(c, tk, designicons.Commits(), u.t("chromeAllCommits"), func() { u.selectNavTab(1) }, u.middleTab == 1)
		u.chromeNavIcon(c, tk, designicons.Search(), u.t("chromeSearch"), func() { u.selectNavTab(2) }, u.middleTab == 2)
		ui.Column(c).Grow(1).MinHeight(0)
		u.chromeNavIcon(c, tk, designicons.Branch(), u.t("branchesTitle"), func() { u.setNavHidden(false) }, false)
	})
}

// setNavHidden folds (hidden) or unfolds the navigation column.
func (u *UI) setNavHidden(hidden bool) {
	p := u.prefs
	p.NavHidden = hidden
	u.setPreferences(p)
}

// chromeNavIcon is one icon of the collapsed navigation, tinted like
// chromeNavItem when selected.
func (u *UI) chromeNavIcon(c *ui.Context, tk kitTokens, icon *ui.SVG, label string, act func(), selected bool) {
	bg := ui.Color{}
	if selected && !u.cmp.open {
		bg = tk.sel
	}
	b := ui.ButtonBase(c).FillWidth().Height(chromeNavRowHeight).Radius(9).
		Background(bg).Label(label)
	b.Tooltip(label)
	b.Children(func() {
		ui.Icon(c, icon).Size(16, 16).TextColor(tk.text)
	})
	u.chromeMarkFocus(b)
	if b.Clicked() {
		act()
	}
}

// selectNavTab switches the middle column to tab, leaving a compare or
// stash view first.
func (u *UI) selectNavTab(tab int) {
	u.leaveCompare()
	u.leaveStash()
	u.middleTab = tab
	if tab != 0 {
		// The History and Search pages read their own query: All commits
		// browses the shown branches, Search reads the text typed.
		u.applySearch()
	}
}

func (u *UI) chromeNavItem(c *ui.Context, tk kitTokens, icon *ui.SVG, label string, selected bool, tab int) {
	bg := ui.Color{}
	if selected && !u.cmp.open {
		bg = tk.sel
	}
	b := ui.ButtonBase(c).FillWidth().Height(chromeNavRowHeight).Padding(0, 10).Gap(8).
		Radius(9).Background(bg).Label(label).AlignItems(ui.Center)
	b.Children(func() {
		ui.Icon(c, icon).Size(16, 16).TextColor(tk.text)
		text := ui.Text(c, label).FontSize(13).TextColor(tk.text).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		if selected {
			text.FontWeight(600)
		}
		if tab == 1 {
			ui.Text(c, strconv.Itoa(u.chromeHistoryCount())).FontSize(12).TextColor(tk.muted)
		}
	})
	u.chromeMarkFocus(b)
	if b.Clicked() {
		u.selectNavTab(tab)
	}
}

func (u *UI) chromeNotice(c *ui.Context, tk kitTokens) {
	if u.notice == nil {
		return
	}
	ui.Column(c).FillWidth().Padding(8).Gap(4).Radius(9).Background(tk.del.Alpha(.12)).Shrink(0).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, u.t("error"+string(u.notice.code))).Wrap().Grow(1).TextColor(tk.del)
			d := ui.ButtonBase(c).Label(u.t("dismiss")).Padding(4, 6).Radius(8)
			d.Children(func() {
				ui.Text(c, u.t("dismiss")).FontSize(12).TextColor(tk.muted)
			})
			if d.Clicked() {
				u.notice = nil
			}
		})
		if u.notice != nil && u.notice.detail != "" {
			ui.Text(c, u.notice.detail).Wrap().FontSize(12).TextColor(tk.muted)
		}
	})
}

func (u *UI) chromeFocusRefresh(c *ui.Context) {
	focused := u.chrome.focus.Focused(c)
	if focused && u.chrome.seenFocus && !u.chrome.winFocus {
		u.Refresh()
	}
	u.chrome.winFocus = focused
	u.chrome.seenFocus = true
}

func (u *UI) chromeMarkFocus(e ui.Element) {
	if e.Focused() {
		e.Bind(&u.chrome.focus)
	}
}

// chromeReview draws Current changes or All commits in this shell. Mode
// switching is the navigation column.
func (u *UI) chromeReview(c *ui.Context) {
	if u.stv.open {
		u.chromeStashDetail(c)
		return
	}
	if u.cmp.open {
		u.chromeCompare(c)
		return
	}
	if u.middleTab == 1 {
		u.chromeHistory(c)
		return
	}
	if u.middleTab == 2 {
		u.chromeSearchPage(c)
		return
	}
	u.chromeEnsureFileSelection()
	switch {
	case u.lay.narrow && u.lay.detail:
		u.chromeDiff(c)
	case u.lay.narrow:
		u.chromeMiddle(c)
	default:
		ui.Split(c, &u.middleWidth, func() { u.chromeMiddle(c) }, func() { u.chromeDiff(c) }).Fill()
	}
}

func (u *UI) chromeMiddle(c *ui.Context) {
	ui.Column(c).Fill().MinWidth(0).Children(func() {
		ui.Column(c).Grow(1).FillWidth().MinHeight(0).Children(func() { u.chromeChanges(c) })
		u.chromeComposer(c)
	})
}

func (u *UI) chromeUnpinned() []string {
	pin := make(map[string]bool, len(u.prefs.Pinned))
	for _, root := range u.prefs.Pinned {
		pin[root] = true
	}
	var out []string
	for _, root := range u.prefs.Recent {
		if !pin[root] {
			out = append(out, root)
		}
	}
	// Recent is most-recently-opened first, and opening a repository moves
	// it to the top. Sorting by name keeps the row under the pointer in
	// place when it is clicked.
	sort.SliceStable(out, func(i, j int) bool {
		a, b := strings.ToLower(filepath.Base(out[i])), strings.ToLower(filepath.Base(out[j]))
		if a != b {
			return a < b
		}
		return out[i] < out[j]
	})
	return out
}

func (u *UI) chromeFilter(roots []string, q string) []string {
	if q == "" {
		return roots
	}
	needle := strings.ToLower(q)
	var out []string
	for _, root := range roots {
		if strings.Contains(strings.ToLower(filepath.Base(root)), needle) {
			out = append(out, root)
		}
	}
	return out
}

func (u *UI) chromeShownRepos(repos []string, q string) (shown []string, hidden int) {
	if q != "" || u.chrome.showAll || len(repos) <= chromeRepoVisible {
		return repos, 0
	}
	return repos[:chromeRepoVisible], len(repos) - chromeRepoVisible
}

func (u *UI) pinRepo(root string) {
	p := u.prefs
	p.Pinned = prefs.AddPinned(p.Pinned, root)
	u.savePreferences(p, "chromePinNotSaved")
}

func (u *UI) unpinRepo(root string) {
	p := u.prefs
	p.Pinned = prefs.RemovePinned(p.Pinned, root)
	u.savePreferences(p, "chromePinNotSaved")
}
