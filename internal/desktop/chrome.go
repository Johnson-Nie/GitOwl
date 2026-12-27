package desktop

import (
	"gitowl/internal/desktop/designicons"

	"github.com/egoist/mygo/ui"

	"gitowl/internal/workflow"
)

// Layout numbers measured from the Empty state design board. The board
// lists 91 repositories and "Show 83 more", so eight rows are visible by
// default.
const (
	chromeRailWidth    = 200
	chromeTrafficInset = 58
	chromeNavWidth     = 228
	// chromeNavStripWidth is the navigation column collapsed to icons.
	chromeNavStripWidth = 48
	// chromeNavMinWidth and chromeNavMaxWidth bound the navigation column
	// as its grip drags it wider or narrower.
	chromeNavMinWidth = 160
	chromeNavMaxWidth = 480
	// chromeNavRowHeight is the navigation tree's row height, the design's 30.
	chromeNavRowHeight   = 30
	chromeToolbarHeight  = 52
	chromeBranchHeight   = 28
	chromeRailPadX       = 10
	chromeRailPadBottom  = 10
	chromeRowHeight      = 32
	chromeRepoVisible    = 8
	chromeWelcomeOwl     = 60
	chromeOpenHeight     = 44
	chromeWelcomeMaxText = 460
)

// chromeState is Welcome-column UI that is not a preference: the search
// query, whether Show more has expanded the repository list, and whether
// the window last had keyboard focus so a return can reread the repository.
type chromeState struct {
	query     string
	showAll   bool
	focus     ui.Handle
	winFocus  bool
	seenFocus bool
	// drawerP is the navigation drawer's progress last frame, from 0 shut to
	// 1 open. It decides whether the drawer's scrim is built (chromeDrawer).
	drawerP float32
	// navWidth is the navigation column's width as its grip set it; 0 is
	// chromeNavWidth.
	navWidth  float32
	navFilter string
	navSel    string
	// navItems is this frame's flattened tree; navIdx the selected row in it,
	// -1 for none; navList is the virtual list that draws it.
	navItems          []navEntry
	navIdx            int
	navList           ui.ListState
	navClosed         map[string]bool
	navTags           []string
	navTagRefs        []workflow.Tag // tag names with the commits they point to
	navStashes        []workflow.Stash
	navSubmodules     []workflow.Submodule
	navSubmodulesBusy bool
	navSeq            uint64
	pal               paletteState
	// composerHidden collapses the commit panel to a bar at the bottom of
	// Current changes. The message and draft are kept.
	composerHidden bool
	// bubbleHidden is the folded bar's bubble content dismissed with Esc
	// or a press elsewhere: the message and the draft it showed. New
	// input or a new draft shows the bubble again.
	bubbleHidden string
	// bubbleSeen reports that the bubble was drawn in an earlier frame,
	// so the press that asked for a draft does not dismiss it.
	bubbleSeen bool
	// composerH is the commit panel's height when it was last drawn, which
	// the slide between the bar and the panel needs.
	composerH float32
	// fetchMenuOpen opens the Fetch menu when more than one remote exists.
	fetchMenuOpen bool
}

// chromeWindow lays out the custom-drawn product shell. window() is this
// function: there is no second Onevra header wrapping UI.View.
func chromeWindow(u *UI) func(*ui.Context) {
	return func(c *ui.Context) {
		c.SetTheme(KitTheme(c))
		u.Chrome(c)
	}
}

// Chrome draws the custom frame: a repository rail, a toolbar that insets
// for the system traffic lights, and either Welcome or the open-repository
// shell (toolbar, navigation, review). GitOwl does not draw window dots.
// compactWidth / narrowWidth / railHidden / drawerOpen fold the shell. A wide
// window can hide the repository rail; a compact one shows the navigation as
// a drawer instead.
func (u *UI) Chrome(c *ui.Context) {
	w, _ := c.Size()
	u.lay.compact, u.lay.narrow = w < compactWidth, w < narrowWidth
	if !u.lay.compact {
		u.lay.drawerOpen = false
	}
	u.chromeFocusRefresh(c)
	u.chromeShortcuts(c)
	defer u.flushCopy(c)
	defer u.noteDialogs()
	defer u.menuStateChanged()
	defer u.showToasts(c)
	defer u.pickerDialog(c)
	defer u.discardDialog(c)
	tk := kitDesignTokens(c.Theme().Dark)
	root := ui.Box(c).Fill().Background(tk.bg).Clip()
	if root.FileDragOver() && !u.switchBlocked() {
		root.Background(tk.accent.Alpha(.08)).Border(1, tk.accent.Alpha(.5))
	}
	if files := root.DroppedFiles(); len(files) > 0 {
		u.onDropped(files)
	}
	root.Children(func() {
		ui.Row(c).Fill().Children(func() {
			u.chromeRailSlot(c, tk)
			ui.Column(c).Grow(1).MinWidth(0).FillHeight().Children(func() {
				u.chromeToolbar(c, tk)
				// A wide window fills the height under the toolbar. A narrow one
				// keeps the content's own height, so the commit box and the
				// file list share the room they had.
				row := ui.Row(c).Grow(1).FillWidth().MinHeight(0)
				if !u.lay.narrow {
					row.AlignItems(ui.Stretch)
				}
				row.Children(func() {
					if u.chromeNavInline() {
						if u.navCollapsed() {
							u.chromeNavStrip(c, tk)
						} else {
							u.chromeNav(c, tk)
						}
					}
					if !u.navCollapsed() {
						u.chromeNavGrip(c, tk)
					}
					main := ui.Column(c).Key("chrome-main").Grow(1).FillWidth().MinHeight(0)
					if !u.lay.narrow || u.term.open {
						main.FillHeight()
					}
					main.Children(func() {
						if u.repo != nil && !u.chromeNavShowing() {
							u.chromeNotice(c, tk)
						}
						if u.repo == nil {
							u.chromeWelcome(c, tk)
							return
						}
						if !u.term.open {
							u.chromeReview(c)
							return
						}
						// The terminal spans the review area at the bottom of
						// the window, under the changes and diff columns.
						ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
							ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() { u.chromeReview(c) })
							u.chromeTerminal(c, tk)
						})
					})
				})
			})
		})
		if u.lay.compact && u.repo != nil {
			u.chromeDrawer(c, tk)
		}
	})
	u.settingsDialog(c)
	u.chromeSyncDialogs(c)
	u.chromeBlameDialog(c)
	u.chromeInteractiveRebaseDialog(c)
	u.chromeIdentityDialog(c)
	u.chromeBranchDialogs(c)
	u.paletteDialog(c)
	u.requestDialog(c)
}

// chromeShortcuts registers the seven command-palette shortcuts, ⌘K, ⌘\,
// which folds the navigation column, and ⌘S, which saves the embedded
// editor. ⌘T makes a terminal tab, and while the terminal shows, ⌘⇧[ / ⌘⇧]
// cycle its tabs and ⌘⌥W closes the active one. Close repository, ⌘O, ⌘F and
// printed popover keys are not bound.
func (u *UI) chromeShortcuts(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyK) {
		u.togglePalette()
		return
	}
	if u.chrome.pal.open {
		if c.Shortcut(0, ui.KeyEnter) {
			u.runPaletteRow()
		}
		if c.Shortcut(0, ui.KeyEscape) {
			u.closePalette()
		}
		if c.Shortcut(0, ui.KeyUp) {
			u.movePalette(-1)
		}
		if c.Shortcut(0, ui.KeyDown) {
			u.movePalette(1)
		}
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyT) {
		u.newTerminalTab()
		return
	}
	if u.term.open {
		if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyBracketLeft) {
			u.cycleTerminalTab(-1)
			return
		}
		if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyBracketRight) {
			u.cycleTerminalTab(1)
			return
		}
		if c.Shortcut(ui.Cmd|ui.Alt, ui.KeyW) {
			u.closeTerminalTab()
			return
		}
	}
	if u.chromeNavInline() && c.Shortcut(ui.Cmd, ui.KeyBackslash) {
		u.toggleNav()
		return
	}
	if u.editorPane.open && c.Shortcut(ui.Cmd, ui.KeyS) {
		u.saveEditor()
	}
	for _, a := range paletteActions {
		if k, ok := paletteKeys[a]; ok && c.Shortcut(k.mods, k.key) {
			u.Do(a)
		}
	}
}

func (u *UI) chromeToolbar(c *ui.Context, tk kitTokens) {
	title := "GitOwl"
	if u.repo != nil {
		title = u.repo.Name()
	}
	ui.Row(c).FillWidth().Height(chromeToolbarHeight).Padding(0, 14).Gap(8).
		AlignItems(ui.Center).Background(tk.bg).Border(1, tk.border).DragWindow().Children(func() {
		if u.repo != nil && !u.chromeRailInline() {
			// The rail is hidden: its toggle moves here, clear of the
			// traffic lights.
			ui.Box(c).Width(chromeTrafficInset).Shrink(0)
			u.chromeSidebarToggle(c, tk)
		}
		ui.Text(c, title).Bold().FontSize(14).TextColor(tk.text).SingleLine().Ellipsis("…").Shrink(0)
		if u.repo == nil {
			return
		}
		u.chromeBranch(c, tk)
		if u.snap.Unborn() {
			ui.Row(c).Height(chromeBranchHeight).Padding(0, 10).Radius(999).
				Background(tk.fill).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, u.t("noCommitsYet")).FontSize(12).TextColor(tk.muted).SingleLine()
			})
		}
		ui.Text(c, homeShort(u.repo.Root())).FontSize(12).TextColor(tk.muted).Font("Menlo").
			SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		u.chromeToolbarActions(c, tk)
	})
}

func (u *UI) chromeBranch(c *ui.Context, tk kitTokens) {
	text, bg, bd, fg := u.snap.Branch, tk.accent.Alpha(.12), tk.accent.Alpha(.12), tk.acx
	if u.snap.Detached {
		text, bg, bd, fg = u.t("worktreeDetached", "hash", shortHash(u.snap.Head)), tk.warn.Alpha(.12), tk.warn.Alpha(.3), tk.warn
	}
	if text == "" {
		return
	}
	ui.Row(c).Height(chromeBranchHeight).Padding(0, 12).Radius(999).
		Background(bg).Border(1, bd).AlignItems(ui.Center).Shrink(1).MinWidth(0).MaxWidth(220).
		Children(func() {
			ui.Text(c, text).FontSize(13).FontWeight(600).TextColor(fg).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
		})
}

func (u *UI) chromeToolbarActions(c *ui.Context, tk kitTokens) {
	iconOnly := u.lay.narrow
	chromeSegGroup(c, tk, func() {
		u.chromeFetchButton(c, tk, iconOnly, true)
		chromeSegDivider(c, tk)
		u.chromePullButton(c, tk, iconOnly, true)
		chromeSegDivider(c, tk)
		u.chromePushButton(c, tk, iconOnly, true)
		chromeSegDivider(c, tk)
		// Only nothing to stash dims Stash. A write in flight leaves it lit;
		// Do ignores the press meanwhile.
		stashOff := u.repo == nil || u.snap.Clean()
		// Disabled controls hide tooltips, so Stash stays live and dims; its
		// tooltip says why it cannot run.
		stash := chromeToolButtonSeg(c, designicons.Stash(), u.t("stash"), tk, iconOnly, false, "", true, false)
		if stashOff {
			if u.snap.Clean() {
				stash.Tooltip(u.t("errorNothingToStash")).Description(u.t("errorNothingToStash"))
			}
			stash.Opacity(.45)
		}
		u.chromeMarkFocus(stash)
		if stash.Clicked() {
			u.Do(ActionStash)
		}
	})
	ui.Box(c).Width(8).Shrink(0)
	chromeSegGroup(c, tk, func() {
		ed := chromeToolButtonSeg(c, designicons.Editor(), u.t("kitEditor"), tk, iconOnly, false, "", true, false)
		u.chromeMarkFocus(ed)
		if ed.Clicked() {
			u.Do(ActionEditor)
		}
		chromeSegDivider(c, tk)
		term := chromeToolButtonSeg(c, designicons.Terminal(), u.t("kitTerminal"), tk, iconOnly, false, "", true, false)
		if u.term.open {
			term.Background(tk.sel) // the terminal is showing
		}
		u.chromeMarkFocus(term)
		if term.Clicked() {
			u.Do(ActionTerminal)
		}
		chromeSegDivider(c, tk)
		finder := chromeToolButtonSeg(c, designicons.Finder(), u.t("kitFinder"), tk, iconOnly, false, "", true, false)
		u.chromeMarkFocus(finder)
		if finder.Clicked() {
			u.Do(ActionFinder)
		}
	})
}

// chromeSegGroup draws toolbar buttons that share one border, as the design's
// Fetch/Pull/Push/Stash and Editor/Terminal/Finder groups do.
func chromeSegGroup(c *ui.Context, tk kitTokens, body func()) {
	ui.Row(c).Height(kitToolbarH).Radius(12).Border(1, tk.bd2).Background(tk.surf).
		AlignItems(ui.Center).Shrink(0).Clip().Children(body)
}

// chromeSegDivider is the 1 DIP rule between two buttons of a group.
func chromeSegDivider(c *ui.Context, tk kitTokens) {
	ui.Box(c).Width(1).Height(kitToolbarH).Background(tk.bd2).Shrink(0)
}

func chromeToolButton(c *ui.Context, icon *ui.SVG, label string, tk kitTokens, iconOnly, disabled bool, count string) ui.Element {
	return chromeToolButtonSeg(c, icon, label, tk, iconOnly, disabled, count, false, false)
}

// chromeToolButtonSeg draws one toolbar button. In a group (seg) it has no
// border of its own. chevron adds the menu chevron that Pull and Push show.
func chromeToolButtonSeg(c *ui.Context, icon *ui.SVG, label string, tk kitTokens, iconOnly, disabled bool, count string, seg, chevron bool) ui.Element {
	if !seg && iconOnly {
		return kitIconButton(c, icon, label, tk, disabled)
	}
	color := tk.text
	if disabled {
		color = tk.dis
	}
	b := ui.ButtonBase(c).Label(label).Disabled(disabled).AlignItems(ui.Center)
	switch {
	case seg && iconOnly:
		b.Size(kitToolbarH, kitToolbarH)
	case seg:
		b.Height(kitToolbarH).Padding(0, 12).Gap(6)
	default:
		b.Height(kitToolbarH).Padding(0, 10).Gap(6).Radius(12).Background(tk.surf).Border(1, tk.bd2)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(16, 16).TextColor(color)
		if iconOnly {
			return
		}
		ui.Text(c, label).FontSize(13).FontWeight(500).SingleLine()
		if count != "" {
			ui.Text(c, count).FontSize(11).TextColor(tk.muted).Font("Menlo").SingleLine()
		}
		if chevron {
			ui.Icon(c, designicons.ChevronDown()).Size(12, 12).TextColor(tk.muted)
		}
	})
	return b
}
