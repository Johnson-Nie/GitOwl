package desktop

import (
	"context"

	"github.com/egoist/mygo/ui"

	"gitowl/internal/workflow"
)

type rebaseState struct {
	open    bool
	base    string
	steps   []workflow.RebaseStep
	loading bool
	err     *notice
	seq     uint64
}

func (u *UI) openInteractiveRebase(base string) {
	repo := u.repo
	if repo == nil || base == "" || u.writing() || u.snap.Detached {
		return
	}
	rb := &u.rebase
	rb.seq++
	seq := rb.seq
	rb.open, rb.base, rb.steps, rb.loading, rb.err = true, base, nil, true, nil
	u.background(func() func() {
		steps, err := repo.RebasePlan(context.Background(), base)
		return func() {
			if seq != u.rebase.seq || repo != u.repo {
				return
			}
			u.rebase.loading = false
			if err != nil {
				u.rebase.err = noticeOf(err)
				return
			}
			u.rebase.steps = steps
		}
	})
}

func (u *UI) closeInteractiveRebase() {
	u.rebase.seq++
	u.rebase.open = false
}

func (u *UI) runInteractiveRebase() {
	repo := u.repo
	if repo == nil || len(u.rebase.steps) == 0 || u.writing() {
		return
	}
	base := u.rebase.base
	steps := append([]workflow.RebaseStep(nil), u.rebase.steps...)
	u.closeInteractiveRebase()
	u.branchOp(base, func(r *workflow.Repository) (workflow.Snapshot, workflow.Branches, error) {
		snap, err := r.InteractiveRebase(context.Background(), base, steps)
		if snap.Root == "" {
			return snap, workflow.Branches{}, err
		}
		br, berr := r.Branches(context.Background())
		if err == nil {
			err = berr
		}
		return snap, br, err
	}, func(err error) {
		u.loadConflictState()
		if err != nil {
			u.report(err)
			return
		}
		u.middleTab = 0
		u.toast("success", u.t("rebaseCompleteToast"))
	})
}

func nextRebaseAction(a workflow.RebaseAction) workflow.RebaseAction {
	switch a {
	case workflow.RebasePick:
		return workflow.RebaseSquash
	case workflow.RebaseSquash:
		return workflow.RebaseFixup
	case workflow.RebaseFixup:
		return workflow.RebaseDrop
	default:
		return workflow.RebasePick
	}
}

func (u *UI) chromeInteractiveRebaseDialog(c *ui.Context) {
	rb := &u.rebase
	if !rb.open {
		return
	}
	tk := kitDesignTokens(c.Theme().Dark)
	title := u.t("interactiveRebaseTitle")
	ui.Box(c).Key("interactiveRebaseDialog").Children(func() {
		ui.Overlay(c, func() {
			w, h := c.Size()
			width := min(float32(640), w-48)
			height := min(float32(480), h-80)
			back := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
				Background(ui.RGBA(0, 0, 0, .24)).Modal().Transition(dialogFade)
			if back.Clicked() || back.OverlayShortcut(0, ui.KeyEscape) {
				u.closeInteractiveRebase()
			}
			back.Children(func() {
				panel := ui.Column(c).Role(ui.RoleDialog).Label(title).
					Absolute().Left(max(0, (w-width)/2)).Top(max(float32(40), (h-height)/2)).
					Width(width).Height(height).Padding(18).Gap(10).Radius(14).Background(tk.bg).Clip().
					Shadow(0, 20, 60, 0, ui.RGBA(0, 0, 0, 0.25))
				panel.Clicked()
				panel.Children(func() {
					ui.Text(c, title).FontWeight(600).FontSize(15).TextColor(tk.text)
					ui.Text(c, u.t("interactiveRebaseBody", "base", workflow.CommitInfo{Hash: rb.base}.Short())).FontSize(12).TextColor(tk.muted)
					if rb.err != nil {
						ui.Text(c, u.t("error"+string(rb.err.code))).Wrap().TextColor(tk.del)
					}
					switch {
					case rb.loading:
						ui.Column(c).Grow(1).FillWidth().Center().Gap(8).Children(func() {
							kitSpinner(c, tk, 16)
							ui.Text(c, u.t("historyLoading")).FontSize(13).TextColor(tk.muted)
						})
					case len(rb.steps) == 0:
						ui.Column(c).Grow(1).FillWidth().Center().Children(func() {
							ui.Text(c, u.t("interactiveRebaseEmpty")).FontSize(13).TextColor(tk.muted)
						})
					default:
						ui.Scroll(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
							ui.Column(c).FillWidth().Gap(4).Children(func() {
								for i := range rb.steps {
									idx := i
									st := &rb.steps[idx]
									ui.Row(c).FillWidth().Gap(8).Padding(4, 8).Radius(8).Background(tk.surf).AlignItems(ui.Center).Children(func() {
										if kitSecondaryButton(c, string(st.Action), tk, false).Height(24).Width(68).Clicked() {
											st.Action = nextRebaseAction(st.Action)
										}
										ui.Text(c, st.Short()).Font("monospace").FontSize(11).TextColor(tk.accent).Shrink(0)
										ui.Text(c, st.Subject).FontSize(12).TextColor(tk.text).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
										if kitSecondaryButton(c, "↑", tk, idx == 0).Height(24).Clicked() && idx > 0 {
											rb.steps[idx-1], rb.steps[idx] = rb.steps[idx], rb.steps[idx-1]
										}
										if kitSecondaryButton(c, "↓", tk, idx == len(rb.steps)-1).Height(24).Clicked() && idx < len(rb.steps)-1 {
											rb.steps[idx+1], rb.steps[idx] = rb.steps[idx], rb.steps[idx+1]
										}
									})
								}
							})
						})
					}
					ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Shrink(0).Children(func() {
						if kitSecondaryButton(c, u.t("cancel"), tk, false).Clicked() {
							u.closeInteractiveRebase()
						}
						if kitPrimaryButton(c, u.t("interactiveRebaseRun"), tk, rb.loading || len(rb.steps) == 0).Clicked() {
							u.runInteractiveRebase()
						}
					})
				})
			})
		})
	})
}
