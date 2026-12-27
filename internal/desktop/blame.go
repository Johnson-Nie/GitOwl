package desktop

import (
	"context"
	"strconv"

	"github.com/egoist/mygo/ui"

	"gitowl/internal/workflow"
)

type blameState struct {
	open    bool
	path    string
	lines   []workflow.BlameLine
	loading bool
	err     *notice
	seq     uint64
}

func (u *UI) showFileHistory(path string) {
	if path == "" {
		return
	}
	u.selectNavTab(2)
	u.hist.field = workflow.FieldPath
	u.hist.text = path
	u.applySearch()
}

func (u *UI) openBlame(path string) {
	repo := u.repo
	if repo == nil || path == "" {
		return
	}
	b := &u.blame
	b.seq++
	seq := b.seq
	b.open, b.path, b.lines, b.loading, b.err = true, path, nil, true, nil
	u.background(func() func() {
		lines, err := repo.Blame(context.Background(), path)
		return func() {
			if seq != u.blame.seq || repo != u.repo {
				return
			}
			u.blame.loading = false
			if err != nil {
				u.blame.err = noticeOf(err)
				return
			}
			u.blame.lines = lines
		}
	})
}

func (u *UI) closeBlame() {
	u.blame.seq++
	u.blame.open = false
}

func (u *UI) chromeBlameDialog(c *ui.Context) {
	b := &u.blame
	if !b.open {
		return
	}
	tk := kitDesignTokens(c.Theme().Dark)
	title := u.t("blameTitle", "path", b.path)
	ui.Box(c).Key("blameDialog").Children(func() {
		ui.Overlay(c, func() {
			w, h := c.Size()
			width := min(float32(920), w-48)
			height := min(float32(620), h-72)
			back := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
				Background(ui.RGBA(0, 0, 0, .24)).Modal().Transition(dialogFade)
			if back.Clicked() || back.OverlayShortcut(0, ui.KeyEscape) {
				u.closeBlame()
			}
			back.Children(func() {
				panel := ui.Column(c).Role(ui.RoleDialog).Label(title).
					Absolute().Left(max(0, (w-width)/2)).Top(max(float32(36), (h-height)/2)).
					Width(width).Height(height).Padding(16).Gap(10).Radius(14).Background(tk.bg).Clip().
					Shadow(0, 20, 60, 0, ui.RGBA(0, 0, 0, 0.25))
				panel.Clicked()
				panel.Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Shrink(0).Children(func() {
						ui.Text(c, title).FontWeight(600).FontSize(15).TextColor(tk.text).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
						if kitSecondaryButton(c, u.t("previewClose"), tk, false).Height(26).Clicked() {
							u.closeBlame()
						}
					})
					ui.Box(c).FillWidth().Height(1).Background(tk.bd3).Shrink(0)
					switch {
					case b.loading:
						ui.Column(c).Grow(1).FillWidth().Center().Gap(8).Children(func() {
							kitSpinner(c, tk, 16)
							ui.Text(c, u.t("blameLoading")).FontSize(13).TextColor(tk.muted)
						})
					case b.err != nil:
						ui.Column(c).Grow(1).FillWidth().Center().Gap(8).Children(func() {
							ui.Text(c, u.t("error"+string(b.err.code))).Wrap().TextColor(tk.del)
						})
					case len(b.lines) == 0:
						ui.Column(c).Grow(1).FillWidth().Center().Children(func() {
							ui.Text(c, u.t("blameEmpty")).FontSize(13).TextColor(tk.muted)
						})
					default:
						ui.Scroll(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
							for _, ln := range b.lines {
								ui.Row(c).FillWidth().Gap(10).Padding(2, 6).AlignItems(ui.Center).Children(func() {
									ui.Text(c, ln.Short()).Font("monospace").FontSize(11).TextColor(tk.accent).Width(58).Shrink(0).SingleLine()
									ui.Text(c, ln.Date).Font("monospace").FontSize(11).TextColor(tk.muted).Width(78).Shrink(0).SingleLine()
									ui.Text(c, ln.Author).FontSize(11).TextColor(tk.muted).Width(110).Shrink(0).SingleLine().Ellipsis("…")
									ui.Text(c, strconv.Itoa(ln.Line)).Font("monospace").FontSize(11).TextColor(tk.muted).Width(36).Shrink(0).SingleLine()
									ui.Text(c, ln.Text).Font("monospace").FontSize(12).TextColor(tk.text).Grow(1).MinWidth(0).SingleLine()
								})
							}
						})
					}
				})
			})
		})
	})
}
