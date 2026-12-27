package desktop

import (
	"context"

	"gitowl/internal/workflow"
)

type conflictUIState struct {
	status workflow.ConflictStatus
	busy   bool
	seq    uint64
}

func (u *UI) loadConflictState() {
	repo := u.repo
	if repo == nil {
		return
	}
	u.conflict.seq++
	seq := u.conflict.seq
	u.background(func() func() {
		st, err := repo.ConflictState(context.Background())
		return func() {
			if repo != u.repo || seq != u.conflict.seq || err != nil {
				return
			}
			u.conflict.status = st
		}
	})
}

func (u *UI) resolveConflictFile(path string) {
	repo := u.repo
	if repo == nil || u.writing() || u.conflict.busy {
		return
	}
	u.conflict.busy = true
	u.conflict.seq++
	seq := u.conflict.seq
	u.background(func() func() {
		snap, err := repo.ResolveConflictFile(context.Background(), path)
		var st workflow.ConflictStatus
		if err == nil {
			st, _ = repo.ConflictState(context.Background())
		}
		return func() {
			if repo != u.repo || seq != u.conflict.seq {
				return
			}
			u.conflict.busy = false
			if snap.Root != "" {
				u.setSnapshot(snap)
			}
			if err != nil {
				u.report(err)
				u.loadConflictState()
				return
			}
			u.conflict.status = st
		}
	})
}

func (u *UI) resolveConflictSide(path string, side workflow.ConflictSide) {
	repo := u.repo
	if repo == nil || u.writing() || u.conflict.busy {
		return
	}
	u.conflict.busy = true
	u.conflict.seq++
	seq := u.conflict.seq
	u.background(func() func() {
		snap, err := repo.ResolveConflictSide(context.Background(), path, side)
		var st workflow.ConflictStatus
		if err == nil {
			st, _ = repo.ConflictState(context.Background())
		}
		return func() {
			if repo != u.repo || seq != u.conflict.seq {
				return
			}
			u.conflict.busy = false
			if snap.Root != "" {
				u.setSnapshot(snap)
			}
			if err != nil {
				u.report(err)
				u.loadConflictState()
				return
			}
			u.conflict.status = st
			u.refreshAfterRevert()
		}
	})
}

func (u *UI) abortConflict() {
	repo := u.repo
	if repo == nil || u.writing() || u.conflict.busy {
		return
	}
	u.conflict.busy = true
	u.conflict.seq++
	seq := u.conflict.seq
	u.background(func() func() {
		snap, err := repo.AbortConflict(context.Background())
		var st workflow.ConflictStatus
		if err == nil {
			st, _ = repo.ConflictState(context.Background())
		}
		return func() {
			if repo != u.repo || seq != u.conflict.seq {
				return
			}
			u.conflict.busy = false
			if snap.Root != "" {
				u.setSnapshot(snap)
			}
			if err != nil {
				u.report(err)
				u.loadConflictState()
				return
			}
			u.conflict.status = st
			u.refreshAfterRevert()
		}
	})
}

func (u *UI) continueConflict() {
	repo := u.repo
	if repo == nil || u.writing() || u.conflict.busy || !u.conflict.status.AllResolved() {
		return
	}
	u.conflict.busy = true
	u.conflict.seq++
	seq := u.conflict.seq
	u.background(func() func() {
		snap, err := repo.ContinueConflict(context.Background())
		var st workflow.ConflictStatus
		if err == nil {
			st, _ = repo.ConflictState(context.Background())
		}
		return func() {
			if repo != u.repo || seq != u.conflict.seq {
				return
			}
			u.conflict.busy = false
			if snap.Root != "" {
				u.setSnapshot(snap)
			}
			if err != nil {
				u.report(err)
				u.loadConflictState()
				return
			}
			u.conflict.status = st
			u.refreshAfterRevert()
		}
	})
}
