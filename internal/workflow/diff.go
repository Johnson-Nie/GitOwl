package workflow

import (
	"bytes"
	"context"
	"strings"

	"gitowl/internal/git"
)

// MaxPatchBytes is the largest patch GitOwl shows as text; larger ones are
// reported as TooLarge rather than cut short.
const MaxPatchBytes = 4 << 20

// Diff is one file's change, as GitOwl presents it for review.
type Diff struct {
	Change Change
	// Patch is Git's unified diff of the file, empty when no text is shown.
	Patch string
	// Binary marks content Git does not show as text.
	Binary bool
	// TooLarge marks a patch over MaxPatchBytes.
	TooLarge bool
	// Submodule marks a nested repository, whose content is not shown.
	Submodule bool
	// Conflicted marks an unmerged path, handled from Current changes.
	Conflicted bool
	// NoTextChange marks a change without lines, such as a mode change or
	// an empty file added.
	NoTextChange bool
	// NoHunks says why the diff cannot be staged or unstaged by hunk, ""
	// when it can (StageHunk, UnstageHunk).
	NoHunks Code
}

// HasText reports whether Patch holds lines to show.
func (d Diff) HasText() bool {
	return d.Patch != "" && !d.Binary && !d.TooLarge && !d.Submodule && !d.Conflicted && !d.NoTextChange
}

// diffOptions keep Git's output in the shape GitOwl parses, whatever the
// user's configuration says.
var diffOptions = []string{
	"--no-ext-diff", "--no-textconv", "--no-color", "--no-relative",
	"--src-prefix=a/", "--dst-prefix=b/", "--submodule=short", "--find-renames",
}

// CodeDiffIgnoreWhitespace marks a diff read with whitespace ignored, where
// hunk staging is disabled because line context may differ from the file.
const CodeDiffIgnoreWhitespace Code = "DiffIgnoreWhitespace"

// DiffOptions configures optional flags for reading a diff.
type DiffOptions struct {
	IgnoreWhitespace bool
}

// FileDiff returns ch's diff in its area: the index against HEAD for staged
// changes (against the empty tree before the first commit), the working tree
// against the index for unstaged ones, and the whole file for untracked ones.
func (r *Repository) FileDiff(ctx context.Context, ch Change) (Diff, error) {
	return r.FileDiffWith(ctx, ch, DiffOptions{})
}

// FileDiffWith returns ch's diff with the requested options. When
// IgnoreWhitespace is set, hunk actions are disabled (NoHunks is set to
// CodeDiffIgnoreWhitespace).
func (r *Repository) FileDiffWith(ctx context.Context, ch Change, opts DiffOptions) (Diff, error) {
	d, err := r.fileDiff(ctx, ch, opts)
	if err == nil {
		if opts.IgnoreWhitespace {
			if d.HasText() {
				d.NoHunks = CodeDiffIgnoreWhitespace
			}
		} else {
			d.NoHunks = hunkSupport(d)
		}
	}
	return d, err
}

func (r *Repository) runDiffLimit(ctx context.Context, ok []int, args ...string) ([]byte, bool, error) {
	out, truncated, _, err := r.app.git.RunLimitStatus(ctx, r.root, MaxPatchBytes, ok, args...)
	return out, truncated, gitFailure(err)
}

func (r *Repository) fileDiff(ctx context.Context, ch Change, opts DiffOptions) (Diff, error) {
	d := Diff{Change: ch}
	switch {
	case ch.Conflicted:
		d.Conflicted = true
		return d, nil
	case ch.Submodule, ch.Area == Untracked && strings.HasSuffix(ch.Path, "/"):
		d.Submodule = true
		return d, nil
	}
	extra := diffOptions
	if opts.IgnoreWhitespace {
		extra = append(append([]string(nil), diffOptions...), "-w")
	}
	var out []byte
	var truncated bool
	var err error
	switch ch.Area {
	case Staged:
		args := append([]string{"--literal-pathspecs", "diff", "--cached"}, extra...)
		args = append(args, "--", ch.Path)
		if ch.OrigPath != "" {
			args = append(args, ch.OrigPath)
		}
		out, truncated, err = r.runDiffLimit(ctx, nil, args...)
	case Unstaged:
		args := append([]string{"--literal-pathspecs", "diff"}, extra...)
		out, truncated, err = r.runDiffLimit(ctx, nil, append(args, "--", ch.Path)...)
	case Untracked:
		args := append([]string{"diff", "--no-index"}, extra...)
		out, truncated, err = r.runDiffLimit(ctx, []int{1}, append(args, "--", "/dev/null", ch.Path)...)
	}
	if err != nil {
		return Diff{}, err
	}
	if truncated {
		d.TooLarge = true
		return d, nil
	}
	return classify(d, out), nil
}

func classify(d Diff, out []byte) Diff {
	if len(out) > MaxPatchBytes {
		d.TooLarge = true
		return d
	}
	for line := range bytes.Lines(out) {
		switch {
		case bytes.HasPrefix(line, []byte("Binary files ")), bytes.HasPrefix(line, []byte("GIT binary patch")):
			d.Binary = true
			return d
		case bytes.HasPrefix(line, []byte("Submodule ")), bytes.HasPrefix(line, []byte("-Subproject commit")), bytes.HasPrefix(line, []byte("+Subproject commit")):
			d.Submodule = true
			return d
		}
	}
	d.Patch = string(out)
	if !bytes.Contains(out, []byte("\n@@ ")) {
		d.NoTextChange = true
	}
	return d
}

// kindLetter is a one-letter summary of a change kind.
func kindLetter(k git.Kind) string {
	return [...]string{"M", "A", "D", "R", "C", "T", "U", "!"}[k]
}

// Letter returns the change's one-letter status, as Git abbreviates it.
func (c Change) Letter() string { return kindLetter(c.Kind) }
