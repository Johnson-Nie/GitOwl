package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RebaseAction is one todo action in an interactive rebase.
type RebaseAction string

const (
	RebasePick   RebaseAction = "pick"
	RebaseSquash RebaseAction = "squash"
	RebaseFixup  RebaseAction = "fixup"
	RebaseDrop   RebaseAction = "drop"
)

// RebaseStep is one commit line in an interactive rebase plan.
type RebaseStep struct {
	Hash    string
	Subject string
	Action  RebaseAction
}

// Short returns the 7-character commit hash prefix.
func (s RebaseStep) Short() string {
	return short(s.Hash)
}

// RebasePlan returns the commits in base..HEAD in rebase order (oldest first),
// each defaulting to RebasePick.
func (r *Repository) RebasePlan(ctx context.Context, base string) ([]RebaseStep, error) {
	if !r.Current() {
		return nil, &Error{Code: CodeRepositoryClosed}
	}
	if _, err := r.verifyRef(ctx, base); err != nil {
		return nil, err
	}
	out, err := r.run(ctx, "log", "--reverse", "--no-merges", "--format=%H%x00%s", base+"..HEAD")
	if err != nil {
		return nil, err
	}
	var steps []RebaseStep
	for line := range strings.Lines(string(out)) {
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if line == "" {
			continue
		}
		hash, subj, ok := strings.Cut(line, "\x00")
		if !ok || hash == "" {
			continue
		}
		steps = append(steps, RebaseStep{Hash: hash, Subject: subj, Action: RebasePick})
	}
	return steps, nil
}

// InteractiveRebase runs git rebase -i onto base using the given todo steps.
// Conflicts return the refreshed snapshot with unmerged markers and nil error
// so the caller can resolve, continue, or abort with the generic conflict API.
func (r *Repository) InteractiveRebase(ctx context.Context, base string, steps []RebaseStep) (Snapshot, error) {
	defer r.lockRepository()()
	if !r.Current() {
		return Snapshot{}, &Error{Code: CodeRepositoryClosed}
	}
	snap, err := r.read(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	if snap.Unborn() {
		return snap, &Error{Code: CodeNoCommitsForBranch}
	}
	if snap.Detached {
		return snap, &Error{Code: CodeIntegrateDetached}
	}
	if busy, err := r.inProgress(ctx); err != nil || busy {
		if err == nil {
			err = &Error{Code: CodeIntegrateInProgress}
		}
		return snap, err
	}
	if !snap.Clean() {
		return snap, &Error{Code: CodeIntegrateDirty}
	}
	if hash, err := r.verifyRef(ctx, base); err != nil {
		return snap, err
	} else if hash == "" {
		return snap, &Error{Code: CodeRefNotFound, Detail: base}
	}

	tmp, err := os.MkdirTemp("", "gitowl-rebase-*")
	if err != nil {
		return snap, err
	}
	defer os.RemoveAll(tmp)

	var todo strings.Builder
	for _, s := range steps {
		act := s.Action
		if act == "" {
			act = RebasePick
		}
		fmt.Fprintf(&todo, "%s %s %s\n", act, s.Hash, s.Subject)
	}
	todoPath := filepath.Join(tmp, "todo")
	if err := os.WriteFile(todoPath, []byte(todo.String()), 0o600); err != nil {
		return snap, err
	}
	scriptPath := filepath.Join(tmp, "seq-editor.sh")
	script := "#!/bin/sh\ncp " + shellQuote(todoPath) + " \"$1\"\n"
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		return snap, err
	}

	_, _, opErr := r.app.git.RunStatus(ctx, r.root, nil, []int{1},
		"-c", "sequence.editor="+scriptPath,
		"-c", "core.editor=true",
		"rebase", "-i", "--", base)
	after, aerr := r.read(ctx)
	if aerr != nil {
		if opErr != nil {
			return snap, gitFailure(opErr)
		}
		return snap, aerr
	}
	if conflicted(after) {
		return after, nil
	}
	if opErr != nil {
		return after, gitFailure(opErr)
	}
	return after, nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
