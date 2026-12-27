package desktop

import (
	"context"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"gitowl/internal/git"
	"gitowl/internal/workflow"
)

func (u *UI) chromeSyncDialogs(c *ui.Context) {
	u.chromeNameDialog(c)
	u.chromeAddRemoteDialog(c)
	u.chromeEditRemoteDialog(c)
	u.chromeRemoveRemoteDialog(c)
	u.chromeDeleteRemoteBranchDialog(c)
}

func (u *UI) chromeNameDialog(c *ui.Context) {
	s := &u.sync.pop
	if !s.nameOpen {
		return
	}
	u.chromeFormDialog(c, u.t("newBranch"), func(tk kitTokens) {
		ui.Text(c, u.t("newBranch")).FontWeight(600).FontSize(15).TextColor(tk.text)
		ui.Text(c, u.t("newBranchOnOriginFrom", "remote", s.remote)).Wrap().FontSize(13).TextColor(tk.muted)
		ui.Text(c, u.t("branchName")).FontSize(12).TextColor(tk.muted)
		field := ui.TextInput(c, &s.name).Height(kitFieldH).FillWidth().
			Label(u.t("branchName")).Placeholder("feature/name").AutoFocus()
		submit := field.Submitted()
		u.chromeFormButtons(c, tk, u.t("createBranch"), func() {
			s.nameOpen, s.name = false, ""
		}, func() {
			name := strings.TrimSpace(s.name)
			if name == "" {
				return
			}
			s.branch, s.newBranch, s.nameOpen, s.name = name, true, false, ""
		}, submit)
	}, func() {
		s.nameOpen, s.name = false, ""
	})
}

func (u *UI) chromeAddRemoteDialog(c *ui.Context) {
	s := &u.sync.pop
	if !s.addOpen {
		return
	}
	u.chromeFormDialog(c, u.t("addRemoteTitle"), func(tk kitTokens) {
		ui.Text(c, u.t("addRemoteTitle")).FontWeight(600).FontSize(15).TextColor(tk.text)
		ui.Text(c, u.t("addRemoteFrom")).Wrap().FontSize(13).TextColor(tk.muted)
		ui.Text(c, u.t("remoteName")).FontSize(12).TextColor(tk.muted)
		name := ui.TextInput(c, &s.addName).Height(kitFieldH).FillWidth().
			Label(u.t("remoteName")).AutoFocus()
		ui.Text(c, u.t("remoteURL")).FontSize(12).TextColor(tk.muted)
		url := ui.TextInput(c, &s.addURL).Height(kitFieldH).FillWidth().Label(u.t("remoteURL"))
		if s.formErr != nil {
			ui.Text(c, u.t("error"+string(s.formErr.code))).Wrap().TextColor(tk.del)
			if s.formErr.detail != "" {
				ui.Text(c, git.Redact(s.formErr.detail)).Wrap().FontSize(12).TextColor(tk.muted)
			}
		}
		u.chromeFormButtons(c, tk, u.t("addRemoteAction"), func() {
			s.addOpen, s.addName, s.addURL, s.formErr = false, "", "", nil
		}, u.confirmAddRemote, name.Submitted() || url.Submitted())
	}, func() {
		s.addOpen, s.addName, s.addURL, s.formErr = false, "", "", nil
	})
}

func (u *UI) chromeFormDialog(c *ui.Context, label string, body func(tk kitTokens), dismiss func()) {
	tk := kitDesignTokens(c.Theme().Dark)
	ui.Box(c).Key("chromeForm:" + label).Children(func() {
		ui.Overlay(c, func() {
			w, h := c.Size()
			width := min(float32(420), w-40)
			back := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
				Background(ui.RGBA(0, 0, 0, .18)).Modal().Transition(dialogFade)
			if back.Clicked() || back.OverlayShortcut(0, ui.KeyEscape) {
				dismiss()
			}
			back.Children(func() {
				panel := ui.Column(c).Role(ui.RoleDialog).Label(label).
					Absolute().Left(max(0, (w-width)/2)).Top(max(float32(80), (h-280)/2)).
					Width(width).Padding(20).Gap(12).Radius(14).Background(tk.bg).Clip().
					Shadow(0, 20, 60, 0, ui.RGBA(0, 0, 0, 0.25))
				panel.Clicked()
				panel.Children(func() { body(tk) })
			})
		})
	})
}

func (u *UI) chromeFormButtons(c *ui.Context, tk kitTokens, primary string, cancel, confirm func(), submit bool) {
	ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
		if kitSecondaryButton(c, u.t("cancel"), tk, false).Clicked() {
			cancel()
		}
		if kitPrimaryButton(c, primary, tk, false).Clicked() || submit {
			confirm()
		}
	})
}

func (u *UI) confirmAddRemote() {
	s := &u.sync.pop
	repo := u.repo
	if repo == nil {
		return
	}
	name, url := strings.TrimSpace(s.addName), strings.TrimSpace(s.addURL)
	info, err := repo.AddRemote(context.Background(), name, url)
	if err != nil {
		s.formErr = noticeOf(err)
		return
	}
	u.sync.info, u.sync.loaded = info, true
	s.remote, s.branch, s.newBranch = name, "", false
	s.addOpen, s.addName, s.addURL, s.formErr = false, "", "", nil
}

func (u *UI) openEditRemote(name string) {
	s := &u.sync.pop
	s.editOpen, s.editName, s.editURL, s.formErr = true, name, "", nil
	for _, rm := range u.sync.info.Remotes {
		if rm.Name == name {
			s.editURL = rm.URL
			break
		}
	}
}

func (u *UI) chromeEditRemoteDialog(c *ui.Context) {
	s := &u.sync.pop
	if !s.editOpen {
		return
	}
	u.chromeFormDialog(c, u.t("editRemoteTitle", "remote", s.editName), func(tk kitTokens) {
		ui.Text(c, u.t("editRemoteTitle", "remote", s.editName)).FontWeight(600).FontSize(15).TextColor(tk.text)
		ui.Text(c, u.t("remoteURL")).FontSize(12).TextColor(tk.muted)
		url := ui.TextInput(c, &s.editURL).Height(kitFieldH).FillWidth().Label(u.t("remoteURL")).AutoFocus()
		if s.formErr != nil {
			ui.Text(c, u.t("error"+string(s.formErr.code))).Wrap().TextColor(tk.del)
			if s.formErr.detail != "" {
				ui.Text(c, git.Redact(s.formErr.detail)).Wrap().FontSize(12).TextColor(tk.muted)
			}
		}
		u.chromeFormButtons(c, tk, u.t("editRemoteSave"), func() {
			s.editOpen, s.editName, s.editURL, s.formErr = false, "", "", nil
		}, u.confirmEditRemote, url.Submitted())
	}, func() {
		s.editOpen, s.editName, s.editURL, s.formErr = false, "", "", nil
	})
}

func (u *UI) confirmEditRemote() {
	s := &u.sync.pop
	repo := u.repo
	if repo == nil {
		return
	}
	info, err := repo.SetRemoteURL(context.Background(), s.editName, strings.TrimSpace(s.editURL))
	if err != nil {
		s.formErr = noticeOf(err)
		return
	}
	u.sync.info, u.sync.loaded = info, true
	u.toast("success", u.t("remoteURLUpdatedToast", "remote", s.editName))
	s.editOpen, s.editName, s.editURL, s.formErr = false, "", "", nil
}

func (u *UI) chromeRemoveRemoteDialog(c *ui.Context) {
	s := &u.sync.pop
	if !s.removeOpen {
		return
	}
	u.chromeFormDialog(c, u.t("removeRemoteTitle", "remote", s.removeName), func(tk kitTokens) {
		ui.Text(c, u.t("removeRemoteTitle", "remote", s.removeName)).FontWeight(600).FontSize(15).TextColor(tk.text)
		ui.Text(c, u.t("removeRemoteBody", "remote", s.removeName)).Wrap().FontSize(13).TextColor(tk.muted)
		if s.formErr != nil {
			ui.Text(c, u.t("error"+string(s.formErr.code))).Wrap().TextColor(tk.del)
		}
		u.chromeFormButtons(c, tk, u.t("removeRemoteConfirm"), func() {
			s.removeOpen, s.removeName, s.formErr = false, "", nil
		}, u.confirmRemoveRemote, false)
	}, func() {
		s.removeOpen, s.removeName, s.formErr = false, "", nil
	})
}

func (u *UI) confirmRemoveRemote() {
	s := &u.sync.pop
	repo := u.repo
	if repo == nil {
		return
	}
	name := s.removeName
	info, err := repo.RemoveRemote(context.Background(), name)
	if err != nil {
		s.formErr = noticeOf(err)
		return
	}
	u.sync.info, u.sync.loaded = info, true
	if s.remote == name {
		s.remote, s.branch, s.newBranch = "", "", false
	}
	s.removeOpen, s.removeName, s.formErr = false, "", nil
	u.loadBranches()
	u.toast("success", u.t("remoteRemovedToast", "remote", name))
}

func (u *UI) chromeDeleteRemoteBranchDialog(c *ui.Context) {
	s := &u.sync.pop
	if !s.delBranchOpen {
		return
	}
	ref := s.delBranchRemote + "/" + s.delBranchName
	u.chromeFormDialog(c, u.t("deleteRemoteBranchTitle", "branch", ref), func(tk kitTokens) {
		ui.Text(c, u.t("deleteRemoteBranchTitle", "branch", ref)).FontWeight(600).FontSize(15).TextColor(tk.text)
		ui.Text(c, u.t("deleteRemoteBranchBody", "remote", s.delBranchRemote, "branch", s.delBranchName)).Wrap().FontSize(13).TextColor(tk.muted)
		if s.formErr != nil {
			ui.Text(c, u.t("error"+string(s.formErr.code))).Wrap().TextColor(tk.del)
		}
		u.chromeFormButtons(c, tk, u.t("deleteRemoteBranchConfirm"), func() {
			s.delBranchOpen, s.delBranchRemote, s.delBranchName, s.formErr = false, "", "", nil
		}, u.confirmDeleteRemoteBranch, false)
	}, func() {
		s.delBranchOpen, s.delBranchRemote, s.delBranchName, s.formErr = false, "", "", nil
	})
}

func (u *UI) confirmDeleteRemoteBranch() {
	s := &u.sync.pop
	repo := u.repo
	if repo == nil {
		return
	}
	remote, branch := s.delBranchRemote, s.delBranchName
	snap, err := repo.DeleteRemoteBranch(context.Background(), remote, branch)
	if err != nil {
		s.formErr = noticeOf(err)
		return
	}
	u.setSnapshot(snap)
	s.delBranchOpen, s.delBranchRemote, s.delBranchName, s.formErr = false, "", "", nil
	u.loadBranches()
	u.toast("success", u.t("remoteBranchDeletedToast", "branch", remote+"/"+branch))
}

func (u *UI) selectPopoverRemote(name string) {
	s := &u.sync.pop
	s.remote, s.newBranch = name, false
	if name == u.sync.info.UpstreamRemote {
		s.branch = u.sync.info.UpstreamBranch
		return
	}
	if bs := u.popoverBranches(name); len(bs) > 0 {
		s.branch = bs[0]
		return
	}
	s.branch = ""
}

func (u *UI) popoverBranches(remote string) []string {
	prefix := remote + "/"
	var out []string
	seen := map[string]bool{}
	for _, rb := range u.br.data.Remote {
		if strings.HasPrefix(rb.Name, prefix) {
			name := strings.TrimPrefix(rb.Name, prefix)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	s := u.sync.pop
	if s.newBranch && s.remote == remote && s.branch != "" && !seen[s.branch] {
		out = append(out, s.branch)
	}
	// The current branch leads the list, so it is the first one a run uses.
	if cur := u.snap.Branch; cur != "" {
		if i := slices.Index(out, cur); i > 0 {
			out = append([]string{cur}, slices.Delete(out, i, i+1)...)
		}
	}
	return out
}

// popoverCommitLimit is how many incoming or outgoing commits the popover lists.
const popoverCommitLimit = 5

// popoverCount is how far one remote branch is ahead of and behind the local
// branch of the same name.
type popoverCount struct {
	ahead, behind int
}

// loadPopoverCommits reads the commits the popover's run would move: Pull's
// incoming commits or Push's outgoing ones, and each remote branch's counts
// against its local branch of the same name. It runs in the background when
// the popover opens and when its remote or branch changes, never on every
// frame, and only the latest read applies. A target that does not exist yet
// lists nothing, and the count summary says so instead.
func (u *UI) loadPopoverCommits() {
	s := &u.sync.pop
	s.incoming, s.outgoing, s.counts = nil, nil, nil
	repo := u.repo
	if repo == nil {
		return
	}
	remote, kind := s.remote, s.kind
	target := u.chromeSyncTarget()
	upstream := u.syncTargetIsUpstream()
	// The branch lists live on the UI thread, so the names are gathered here.
	var names []string
	if remote != "" {
		local := map[string]bool{}
		for _, b := range u.br.data.Local {
			local[b.Name] = true
		}
		for _, name := range u.popoverBranches(remote) {
			if local[name] {
				names = append(names, name)
			}
		}
	}
	u.sync.popSeq++
	seq := u.sync.popSeq
	u.background(func() func() {
		ctx := context.Background()
		counts := map[string]popoverCount{}
		for _, name := range names {
			ahead, behind, err := repo.RangeCounts(ctx, name, remote+"/"+name)
			if err == nil {
				counts[name] = popoverCount{ahead: ahead, behind: behind}
			}
		}
		var incoming, outgoing []workflow.CommitInfo
		if target != "" && upstream {
			switch kind {
			case "pull":
				incoming, _ = repo.RangeCommits(ctx, "HEAD", target, popoverCommitLimit)
			case "push":
				outgoing, _ = repo.RangeCommits(ctx, target, "HEAD", popoverCommitLimit)
			}
		}
		return func() {
			if repo != u.repo || seq != u.sync.popSeq {
				return
			}
			s := &u.sync.pop
			s.counts, s.incoming, s.outgoing = counts, incoming, outgoing
		}
	})
}

// chromeSyncCommits lists the commits of a popover section, each with its
// short hash in monospace, or the section's summary when there are none.
func (u *UI) chromeSyncCommits(c *ui.Context, tk kitTokens, commits []workflow.CommitInfo, summary string) {
	if len(commits) == 0 {
		ui.Box(c).Padding(0, 18, 4, 18).Children(func() {
			ui.Text(c, summary).FontSize(12).TextColor(tk.muted).Wrap()
		})
		return
	}
	ui.Column(c).FillWidth().Padding(0, 0, 4, 0).Children(func() {
		for _, cm := range commits {
			ui.Row(c).FillWidth().Height(26).Padding(0, 18).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(58).Shrink(0).Children(func() {
					ui.Text(c, cm.Short()).Font("Menlo").FontSize(12).TextColor(tk.muted).SingleLine()
				})
				ui.Text(c, cm.Subject).FontSize(13).TextColor(tk.text).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			})
		}
	})
}

func (u *UI) chromeSyncTarget() string {
	s := u.sync.pop
	if s.remote == "" || s.branch == "" {
		if p := u.sync.info.Push; p != nil {
			return p.String()
		}
		if u.sync.info.UpstreamRemote != "" {
			return u.sync.info.UpstreamRemote + "/" + u.sync.info.UpstreamBranch
		}
		return ""
	}
	return s.remote + "/" + s.branch
}

func (u *UI) syncTargetIsUpstream() bool {
	return u.syncTargetIs(u.sync.pop.remote, u.sync.pop.branch)
}

func (u *UI) syncTargetIs(remote, branch string) bool {
	if u.sync.pop.newBranch || remote == "" || branch == "" {
		return false
	}
	return remote == u.sync.info.UpstreamRemote && branch == u.sync.info.UpstreamBranch
}

func (u *UI) chromePushAheadCount() string {
	if !u.syncTargetIsUpstream() && u.sync.pop.kind != "" {
		return ""
	}
	return u.aheadCount()
}

func (u *UI) chromeIncomingSummary() string {
	target := u.chromeSyncTarget()
	if !u.syncTargetIsUpstream() || target == "" {
		return u.t("noUpstreamCommits")
	}
	if u.snap.HasAheadBehind && u.snap.Behind > 0 {
		return u.t("pullBehindCount", "count", u.snap.Behind, "target", target)
	}
	return u.t("upToDateShort")
}

func (u *UI) chromeOutgoingSummary() string {
	target := u.chromeSyncTarget()
	if u.pushCreatesBranch() && target != "" {
		return u.t("pushCreatesBranch", "target", target)
	}
	if !u.syncTargetIsUpstream() {
		return u.t("noUpstreamCommits")
	}
	if u.snap.HasAheadBehind && u.snap.Ahead > 0 {
		return u.t("pushAheadCount", "count", u.snap.Ahead, "target", target)
	}
	return u.t("upToDateShort")
}

func (u *UI) pullActionReason() string {
	s := &u.sync.pop
	switch {
	case u.snap.Detached:
		return u.t("errorPushDetached")
	case u.snap.Unborn():
		return u.t("errorPushUnborn")
	case len(u.sync.info.Remotes) == 0:
		return u.t("errorNoRemote")
	case s.remote == "" || s.branch == "":
		return u.t("errorChooseRemote")
	case u.revertInProgress():
		return u.t("errorRevertInProgress")
	}
	for _, ch := range u.snap.Unstaged {
		if ch.Conflicted {
			return u.t("errorPullConflicts")
		}
	}
	if !s.autostash && !u.snap.Clean() {
		return u.t("errorPullDirty")
	}
	if u.syncTargetIsUpstream() {
		if s.strategy == workflow.PullFastForwardOnly && u.diverged() {
			return u.t("errorPullDiverged")
		}
		if u.snap.HasAheadBehind && u.snap.Behind == 0 {
			return u.t("pullUpToDate", "branch", u.snap.Branch, "upstream", u.chromeSyncTarget())
		}
	}
	return ""
}

func (u *UI) pushActionReason() string {
	s := &u.sync.pop
	switch {
	case u.snap.Detached:
		return u.t("errorPushDetached")
	case u.snap.Unborn():
		return u.t("errorPushUnborn")
	case len(u.sync.info.Remotes) == 0:
		return u.t("errorNoRemote")
	case s.remote == "" || s.branch == "":
		return u.t("errorChooseRemote")
	}
	if s.newBranch {
		return ""
	}
	if u.syncTargetIsUpstream() && u.snap.HasAheadBehind && u.snap.Ahead == 0 {
		return u.t("pushUpToDate", "target", u.chromeSyncTarget())
	}
	return ""
}

func (u *UI) chromeFetch(remote string) {
	if u.fetchBlock() != "" {
		return
	}
	if remote == "" {
		remote = u.sync.info.DefaultFetch()
	}
	if remote == "" {
		// Several remotes and no upstream or origin: nothing to pick from
		// here, so every remote is fetched.
		u.chromeFetchAll()
		return
	}
	u.remoteOp(opFetch, remote, func(ctx context.Context, r *workflow.Repository) (workflow.Snapshot, error) {
		return r.Fetch(ctx, remote)
	}, func(err error) {
		u.chromeRemoteDone(err, false, "fetchedToast", "fetchedToast", "fetchCancelled", "remote", remote)
	})
}

// chromeFetchAll fetches every configured remote.
func (u *UI) chromeFetchAll() {
	if u.fetchBlock() != "" {
		return
	}
	u.remoteOp(opFetch, u.t("fetchAllRemotes"), func(ctx context.Context, r *workflow.Repository) (workflow.Snapshot, error) {
		return r.FetchAll(ctx)
	}, func(err error) {
		u.chromeRemoteDone(err, false, "fetchedAllToast", "fetchedAllToast", "fetchCancelled")
	})
}

func (u *UI) chromeConfirmPull() {
	if u.pullActionReason() != "" || u.writing() {
		return
	}
	s := u.sync.pop
	opts := workflow.PullOptions{
		Remote:    s.remote,
		Branch:    s.branch,
		Strategy:  s.strategy,
		Autostash: s.autostash,
		Prune:     s.prune,
	}
	u.sync.pop.pullOpen, u.sync.pop.kind = false, ""
	var res workflow.PullResult
	target := opts.Remote + "/" + opts.Branch
	u.remoteOp(opPull, target, func(ctx context.Context, r *workflow.Repository) (workflow.Snapshot, error) {
		snap, rr, err := r.PullWith(ctx, opts)
		res = rr
		return snap, err
	}, func(err error) {
		u.chromeRemoteDone(err, res.Commits == 0, "pulledToast", "pullUpToDate", "pullCancelled",
			"count", res.Commits, "branch", u.snap.Branch, "upstream", target)
	})
}

func (u *UI) chromeConfirmPush() {
	if u.pushActionReason() != "" || u.writing() {
		return
	}
	s := u.sync.pop
	opts := workflow.PushOptions{
		Remote:         s.remote,
		Branch:         s.branch,
		SetUpstream:    s.setUpstream,
		PushTags:       s.pushTags,
		ForceWithLease: s.forceLease,
	}
	u.sync.pop.pushOpen, u.sync.pop.kind = false, ""
	var res workflow.PushResult
	target := opts.Remote + "/" + opts.Branch
	u.remoteOp(opPush, target, func(ctx context.Context, r *workflow.Repository) (workflow.Snapshot, error) {
		snap, rr, err := r.PushWith(ctx, opts)
		res = rr
		return snap, err
	}, func(err error) {
		u.chromeRemoteDone(err, res.UpToDate, "pushedToast", "pushUpToDate", "pushCancelled",
			"branch", u.snap.Branch, "target", target)
	})
}

func (u *UI) chromeRemoteDone(err error, upToDate bool, okKey, evenKey, cancelKey string, kv ...any) {
	switch {
	case err == nil && upToDate:
		u.notice = nil
		u.toast("success", u.t(evenKey, kv...))
	case err == nil:
		u.notice = nil
		u.toast("success", u.t(okKey, kv...))
	case workflow.CodeOf(err) == workflow.CodeCancelled:
		u.toast("", u.t(cancelKey))
	default:
		u.report(err)
	}
}
