package workflow

import (
	"context"
	"os"
	"strings"
)

// ConflictSide chooses which side to accept when resolving an unmerged path.
type ConflictSide string

const (
	ConflictOurs   ConflictSide = "ours"
	ConflictTheirs ConflictSide = "theirs"
)

// ConflictKind names an interrupted Git operation in the current worktree.
type ConflictKind string

const (
	ConflictNone       ConflictKind = ""
	ConflictRevert     ConflictKind = "revert"
	ConflictMerge      ConflictKind = "merge"
	ConflictRebase     ConflictKind = "rebase"
	ConflictCherryPick ConflictKind = "cherry-pick"
)

const (
	// CodeConflictMarkers: a file being marked resolved still contains Git conflict markers.
	CodeConflictMarkers Code = "ConflictMarkers"
	// CodeOperationNoProgress: no revert, merge, rebase or cherry-pick is in progress.
	CodeOperationNoProgress Code = "OperationNoProgress"
	// CodeOperationConflicts: unresolved conflicts remain for the active operation.
	CodeOperationConflicts Code = "OperationConflicts"
)

// ConflictStatus reports an in-progress merge, rebase, cherry-pick or revert
// and the unmerged paths still needing resolution.
type ConflictStatus struct {
	Kind       ConflictKind
	Conflicted []string
}

// Active reports whether an operation is currently in progress.
func (s ConflictStatus) Active() bool { return s.Kind != ConflictNone }

// AllResolved reports an in-progress operation whose conflicts are all staged.
func (s ConflictStatus) AllResolved() bool { return s.Active() && len(s.Conflicted) == 0 }

// ConflictState detects whether a revert, merge, rebase or cherry-pick is in
// progress in this worktree and lists its remaining unmerged paths.
func (r *Repository) ConflictState(ctx context.Context) (ConflictStatus, error) {
	if !r.Current() {
		return ConflictStatus{}, &Error{Code: CodeRepositoryClosed}
	}
	return r.conflictState(ctx)
}

func (r *Repository) conflictState(ctx context.Context) (ConflictStatus, error) {
	kind, err := r.detectConflictKind(ctx)
	if err != nil {
		return ConflictStatus{}, err
	}
	if kind == ConflictNone {
		return ConflictStatus{}, nil
	}
	snap, err := r.read(ctx)
	if err != nil {
		return ConflictStatus{}, err
	}
	s := ConflictStatus{Kind: kind}
	seen := map[string]bool{}
	for _, ch := range snap.Unstaged {
		if ch.Conflicted && !seen[ch.Path] {
			seen[ch.Path] = true
			s.Conflicted = append(s.Conflicted, ch.Path)
		}
	}
	return s, nil
}

func (r *Repository) detectConflictKind(ctx context.Context) (ConflictKind, error) {
	checks := []struct {
		name string
		kind ConflictKind
	}{
		{"REVERT_HEAD", ConflictRevert},
		{"MERGE_HEAD", ConflictMerge},
		{"rebase-merge", ConflictRebase},
		{"rebase-apply", ConflictRebase},
		{"CHERRY_PICK_HEAD", ConflictCherryPick},
	}
	for _, chk := range checks {
		p, err := r.gitPath(ctx, chk.name)
		if err != nil {
			return ConflictNone, err
		}
		if _, err := os.Stat(p); err == nil {
			return chk.kind, nil
		} else if !os.IsNotExist(err) {
			return ConflictNone, fail(CodeNoAccess, err)
		}
	}
	return ConflictNone, nil
}

// ResolveConflictFile stages an unmerged path after verifying no conflict
// markers remain in the working-tree file. Unlike MarkResolved, it works for
// merge, rebase, cherry-pick, stash pop and revert conflicts alike.
func (r *Repository) ResolveConflictFile(ctx context.Context, path string) (Snapshot, error) {
	defer r.lockWorktree()()
	if !r.Current() {
		return Snapshot{}, &Error{Code: CodeRepositoryClosed}
	}
	snap, err := r.read(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	isConflicted := false
	for _, ch := range snap.Unstaged {
		if ch.Conflicted && ch.Path == path {
			isConflicted = true
			break
		}
	}
	if !isConflicted {
		return snap, &Error{Code: CodeStateChanged, Detail: path}
	}
	abs, err := r.insidePath(path)
	if err != nil {
		return snap, err
	}
	if _, serr := os.Stat(abs); os.IsNotExist(serr) {
		if _, err := r.run(ctx, "--literal-pathspecs", "rm", "-q", "--", path); err != nil {
			after, _ := r.read(ctx)
			return after, err
		}
		return r.read(ctx)
	}
	if marked, err := hasConflictMarkers(abs); err != nil {
		return snap, err
	} else if marked {
		return snap, &Error{Code: CodeConflictMarkers, Detail: path}
	}
	if _, err := r.run(ctx, "--literal-pathspecs", "add", "--", path); err != nil {
		after, _ := r.read(ctx)
		return after, err
	}
	return r.read(ctx)
}

// ResolveConflictSide resolves an unmerged path by accepting Git's ours
// (stage 2) or theirs (stage 3) version. When the chosen side deleted the file,
// the path is removed and staged as a deletion.
func (r *Repository) ResolveConflictSide(ctx context.Context, path string, side ConflictSide) (Snapshot, error) {
	defer r.lockWorktree()()
	if !r.Current() {
		return Snapshot{}, &Error{Code: CodeRepositoryClosed}
	}
	if side != ConflictOurs && side != ConflictTheirs {
		return Snapshot{}, &Error{Code: CodeStateChanged, Detail: string(side)}
	}
	snap, err := r.read(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	isConflicted := false
	for _, ch := range snap.Unstaged {
		if ch.Conflicted && ch.Path == path {
			isConflicted = true
			break
		}
	}
	if !isConflicted {
		return snap, &Error{Code: CodeStateChanged, Detail: path}
	}
	if _, err := r.insidePath(path); err != nil {
		return snap, err
	}
	stage := "2"
	if side == ConflictTheirs {
		stage = "3"
	}
	out, err := r.run(ctx, "--literal-pathspecs", "ls-files", "-u", "-z", "--", path)
	if err != nil {
		return snap, err
	}
	hasStage := false
	for entry := range strings.SplitSeq(string(out), "\x00") {
		meta, _, ok := strings.Cut(entry, "\t")
		if !ok {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) >= 3 && fields[2] == stage {
			hasStage = true
			break
		}
	}
	if !hasStage {
		if _, err := r.run(ctx, "--literal-pathspecs", "rm", "-q", "-f", "--", path); err != nil {
			after, _ := r.read(ctx)
			return after, err
		}
		return r.read(ctx)
	}
	if _, err := r.run(ctx, "--literal-pathspecs", "checkout", "--"+string(side), "--", path); err != nil {
		after, _ := r.read(ctx)
		return after, err
	}
	if _, err := r.run(ctx, "--literal-pathspecs", "add", "--", path); err != nil {
		after, _ := r.read(ctx)
		return after, err
	}
	return r.read(ctx)
}

// AbortConflict aborts the active revert, merge, rebase or cherry-pick.
func (r *Repository) AbortConflict(ctx context.Context) (Snapshot, error) {
	defer r.lockWorktree()()
	if !r.Current() {
		return Snapshot{}, &Error{Code: CodeRepositoryClosed}
	}
	kind, err := r.detectConflictKind(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	if kind == ConflictNone {
		snap, _ := r.read(ctx)
		return snap, &Error{Code: CodeOperationNoProgress}
	}
	if _, err := r.run(ctx, string(kind), "--abort"); err != nil {
		after, _ := r.read(ctx)
		return after, err
	}
	return r.read(ctx)
}

// ContinueConflict finishes the active revert, merge, rebase or cherry-pick
// once every conflict has been resolved.
func (r *Repository) ContinueConflict(ctx context.Context) (Snapshot, error) {
	defer r.lockWorktree()()
	if !r.Current() {
		return Snapshot{}, &Error{Code: CodeRepositoryClosed}
	}
	status, err := r.conflictState(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	if !status.Active() {
		snap, _ := r.read(ctx)
		return snap, &Error{Code: CodeOperationNoProgress}
	}
	if len(status.Conflicted) > 0 {
		snap, _ := r.read(ctx)
		return snap, &Error{Code: CodeOperationConflicts}
	}
	if _, err := r.run(ctx, "-c", "core.editor=true", string(status.Kind), "--continue"); err != nil {
		after, _ := r.read(ctx)
		return after, err
	}
	return r.read(ctx)
}
