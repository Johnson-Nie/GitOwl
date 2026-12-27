package desktop

import (
	"gitowl/internal/desktop/designicons"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func (u *UI) chromeRail(c *ui.Context, tk kitTokens) {
	ui.Column(c).Width(chromeRailWidth).FillHeight().Shrink(0).
		Background(tk.rail).Border(1, tk.border).
		Padding(0, chromeRailPadX, chromeRailPadBottom).Children(func() {
		// System traffic lights sit here. GitOwl leaves the inset and
		// does not draw the artboard's red, yellow and green dots.
		ui.Row(c).FillWidth().Height(chromeToolbarHeight).Padding(0, 0, 0, 6).
			AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Box(c).Grow(1)
			if u.repo != nil {
				u.chromeSidebarToggle(c, tk)
			}
		})
		u.chromeSearch(c, tk)
		q := strings.TrimSpace(u.chrome.query)
		pinned := u.chromeFilter(u.prefs.Pinned, q)
		repos := u.chromeFilter(u.chromeUnpinned(), q)
		shown, hidden := u.chromeShownRepos(repos, q)
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Clip().Children(func() {
			u.chromeGroups(c, tk, q, pinned, shown, repos)
		})
		if hidden > 0 {
			label := u.t("chromeShowMore", "count", hidden)
			more := ui.ButtonBase(c).Key("chrome-show-more").FillWidth().Height(26).Padding(6, 10).Justify(ui.Start).Label(label)
			more.Children(func() {
				ui.Text(c, label).FontSize(12).TextColor(tk.acx)
			})
			if more.Clicked() {
				u.chrome.showAll = true
			}
		}
		ui.Box(c).Padding(0, 2).Children(func() {
			ui.Box(c).Size(kitToolbarH, kitToolbarH).Children(func() {
				gear := kitIconButton(c, designicons.Settings(), u.t("settings"), tk, false)
				if u.update.available && u.update.latest != "" {
					gear.Tooltip(u.t("updateAvailable", "version", u.update.latest))
				}
				u.chromeMarkFocus(gear)
				u.focusReturn(gear, "settings")
				if gear.Clicked() {
					u.Do(ActionSettings)
				}
				if u.update.available {
					ui.Box(c).Absolute().Top(2).Right(2).Size(8, 8).Radius(4).Background(tk.accent).Border(1, tk.surf).PassThrough()
				}
			})
		})
	})
}

func (u *UI) chromeSearch(c *ui.Context, tk kitTokens) {
	ui.Row(c).FillWidth().Height(kitFieldH).Radius(10).Gap(8).
		Background(tk.surf).Border(1, tk.bd2).Padding(0, 10).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, designicons.Search()).Size(14, 14).TextColor(tk.muted)
		field := ui.TextInputBase(c, &u.chrome.query).Grow(1).MinWidth(0).FillWidth().
			Label(u.t("chromeSearch")).Placeholder(u.t("chromeSearch"))
		u.chromeMarkFocus(field)
		ui.Text(c, "⌘F").Font("monospace").FontSize(11).TextColor(tk.muted)
	})
}

func (u *UI) chromeGroups(c *ui.Context, tk kitTokens, q string, pinned, shown, repos []string) {
	if q == "" || len(pinned) > 0 {
		u.chromeGroup(c, tk, u.t("chromePinned"), pinned, true, len(pinned))
	}
	if q == "" || len(repos) > 0 {
		u.chromeGroup(c, tk, u.t("chromeRepositories"), shown, false, len(repos))
	}
}

func (u *UI) chromeGroup(c *ui.Context, tk kitTokens, title string, roots []string, pinned bool, total int) {
	ui.Row(c).FillWidth().Padding(14, 8, 6).Justify(ui.SpaceBetween).Children(func() {
		ui.Text(c, title).FontSize(11).FontWeight(600).LetterSpacing(.05).TextColor(tk.muted)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, strconv.Itoa(total)).FontSize(11).TextColor(tk.muted)
			if !pinned {
				u.chromeAddRepositories(c, tk)
			}
		})
	})
	for _, root := range roots {
		u.chromeRow(c, tk, root, pinned)
	}
}

// chromeAddRepositories is the + in the Repositories heading. Its press opens
// a folder picker that takes several folders at once.
func (u *UI) chromeAddRepositories(c *ui.Context, tk kitTokens) {
	label := u.t("chromeAddRepository")
	add := ui.ButtonBase(c).Size(20, 20).Radius(6).Label(label).Shrink(0).
		Disabled(!u.canAddRepositories()).Tooltip(label)
	add.Children(func() {
		ui.Icon(c, designicons.Plus()).Size(12, 12).TextColor(tk.muted)
	})
	if add.Clicked() {
		u.chooseRepositories()
	}
}

func (u *UI) chromeRow(c *ui.Context, tk kitTokens, root string, pinned bool) {
	name := filepath.Base(root)
	current := u.repo != nil && u.repo.Root() == root
	line := ui.Row(c).FillWidth().Height(chromeRowHeight).Gap(8).Padding(0, 6, 0, 10).
		Radius(9).AlignItems(ui.Center).Background(chromeRowFill(tk, current))
	line.ContextMenu(func(m *ui.Menu) { u.chromeRowItems(m, root, pinned) })
	line.Children(func() {
		u.chromeAvatar(c, name)
		// ButtonBase centers its children, so Justify(Start) keeps the
		// name against the avatar. Long names still ellipsize.
		row := ui.ButtonBase(c).Grow(1).MinWidth(0).FillHeight().Justify(ui.Start).AlignItems(ui.Center).Label(name)
		// A row is not dimmed while a Git change writes: each stage would
		// dim and restore it, which flashes. openRecent ignores the click
		// during a write instead.
		row.Children(func() {
			ui.Text(c, name).TextColor(tk.text).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		})
		u.chromeMarkFocus(row)
		if row.Clicked() {
			u.openRecent(root)
		}
		pinLabel := u.t("chromePin", "name", name)
		// Pinned rows show a filled accent pin; unpinned rows show the
		// outline pin in muted text, as the Empty state board does.
		icon, iconColor := designicons.Pin(), tk.muted
		if pinned {
			pinLabel = u.t("chromeUnpin", "name", name)
			icon, iconColor = designicons.PinFilled(), tk.acx
		}
		pin := ui.ButtonBase(c).Size(22, 22).Radius(6).Label(pinLabel)
		pin.Children(func() {
			ui.Icon(c, icon).Size(14, 14).TextColor(iconColor)
		})
		if pin.Clicked() {
			if pinned {
				u.unpinRepo(root)
			} else {
				u.pinRepo(root)
			}
		}
	})
}

// chromeRowItems is the context menu of a repository row. Pin and Unpin change
// only the pinned list. Remove takes the repository off both lists; the
// folder stays on disk and comes back when it is opened again.
func (u *UI) chromeRowItems(m *ui.Menu, root string, pinned bool) {
	name := filepath.Base(root)
	if pinned {
		if m.Item(u.t("chromeUnpin", "name", name)).Chosen() {
			u.unpinRepo(root)
		}
	} else if m.Item(u.t("chromePin", "name", name)).Chosen() {
		u.pinRepo(root)
	}
	m.Separator()
	if m.Item(u.t("chromeRemoveRepo", "name", name)).Chosen() {
		u.forget(root)
	}
}

func chromeRowFill(tk kitTokens, current bool) ui.Color {
	if current {
		return tk.sel
	}
	return ui.Color{}
}

func (u *UI) chromeAvatar(c *ui.Context, name string) {
	letter := "?"
	if r, _ := utf8.DecodeRuneInString(name); r != utf8.RuneError && unicode.IsLetter(r) {
		letter = strings.ToUpper(string(unicode.ToUpper(r)))
	} else if name != "" {
		letter = strings.ToUpper(name[:1])
	}
	palette := []ui.Color{
		ui.Hex("#2563EB"), ui.Hex("#1F9D62"), ui.Hex("#6B5BD6"),
		ui.Hex("#DB2777"), ui.Hex("#7C3AED"), ui.Hex("#D97706"),
	}
	h := 0
	for i := 0; i < len(name); i++ {
		h = h*31 + int(name[i])
	}
	if h < 0 {
		h = -h
	}
	bg := palette[h%len(palette)]
	ui.Box(c).Size(20, 20).Radius(6).Background(bg).Center().Shrink(0).Children(func() {
		ui.Text(c, letter).FontSize(11).FontWeight(700).TextColor(ui.Hex("#FFFFFF"))
	})
}

func (u *UI) chromeWelcome(c *ui.Context, tk kitTokens) {
	ui.Column(c).Fill().Center().Gap(8).Padding(0, 0, 40, 0).Children(func() {
		ui.Image(c, OwlImage()).Size(chromeWelcomeOwl, chromeWelcomeOwl).Label("GitOwl brand")
		ui.Box(c).Padding(6, 0, 0).Children(func() {
			ui.Text(c, u.t("noRepositoryTitle")).FontWeight(700).FontSize(28).LetterSpacing(-.02).TextColor(tk.text)
		})
		ui.Box(c).MaxWidth(chromeWelcomeMaxText).Padding(0, 0, 16, 0).Children(func() {
			ui.Text(c, u.t("chromeWelcomeBody")).FontSize(14).TextColor(tk.muted).Wrap().TextAlign(ui.Center)
		})
		msg := u.chromeAlert()
		if msg != "" {
			ui.Text(c, msg).Wrap().TextColor(tk.del)
		}
		btn := ui.ButtonBase(c).Height(chromeOpenHeight).Padding(0, 26).Radius(12).Gap(8).
			Background(tk.accent).TextColor(tk.onAc).AlignItems(ui.Center).Label(u.t("openRepository"))
		if u.opening {
			btn.Disabled(true).Background(tk.accent.Alpha(.6))
		}
		btn.Children(func() {
			ui.Icon(c, designicons.Folder()).Size(16, 16).TextColor(tk.onAc)
			ui.Text(c, u.t("openRepository")).FontWeight(600).FontSize(14)
		})
		if btn.Clicked() {
			u.chooseRepository()
		}
		ui.Box(c).Padding(6, 0, 0).Children(func() {
			ui.Text(c, u.t("landingDropHint")).TextColor(tk.muted)
		})
	})
}

func (u *UI) chromeAlert() string {
	if u.land.dropError != "" {
		return u.t(u.land.dropError)
	}
	if u.notice != nil {
		return u.t("error" + string(u.notice.code))
	}
	return ""
}

// chromeSidebarToggle is the sidebar icon. In a wide window it hides or shows
// the repository rail; in a compact one it opens the navigation drawer.
func (u *UI) chromeSidebarToggle(c *ui.Context, tk kitTokens) {
	b := kitIconButton(c, designicons.Sidebar(), u.chromeSidebarLabel(), tk, false)
	u.chromeMarkFocus(b)
	if b.Clicked() {
		u.toggleSidebar()
	}
}

func (u *UI) chromeSidebarLabel() string {
	switch {
	case u.lay.compact && u.lay.drawerOpen:
		return u.t("chromeHideNav")
	case u.lay.compact:
		return u.t("chromeShowNav")
	case u.lay.railHidden:
		return u.t("chromeShowRepositories")
	default:
		return u.t("chromeHideRepositories")
	}
}

// chromeRailInline reports whether the repository rail sits beside the
// content. Welcome always shows it. A wide window with a repository open
// can hide it; a compact window keeps it.
