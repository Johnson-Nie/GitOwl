package workflow

import (
	"context"
	"strings"
)

// Submodule describes one submodule reported by `git submodule status`.
type Submodule struct {
	Path        string
	Commit      string
	Describe    string
	Uninitialized bool
	Modified    bool
	Conflict    bool
}

// Submodules lists the repository's configured submodules and their state.
func (r *Repository) Submodules(ctx context.Context) ([]Submodule, error) {
	if !r.Current() {
		return nil, &Error{Code: CodeRepositoryClosed}
	}
	res, err := r.run(ctx, "submodule", "status")
	if err != nil {
		return nil, err
	}
	var out []Submodule
	for _, line := range strings.Split(string(res), "\n") {
		if len(line) < 2 {
			continue
		}
		prefix := line[0]
		rest := strings.TrimSpace(line[1:])
		fields := strings.Fields(rest)
		if len(fields) < 2 {
			continue
		}
		sm := Submodule{
			Commit:        fields[0],
			Path:          fields[1],
			Uninitialized: prefix == '-',
			Modified:      prefix == '+',
			Conflict:      prefix == 'U',
		}
		if len(fields) > 2 {
			sm.Describe = strings.Trim(strings.Join(fields[2:], " "), "()")
		}
		out = append(out, sm)
	}
	return out, nil
}

// UpdateSubmodules runs `git submodule update --init --recursive`.
func (r *Repository) UpdateSubmodules(ctx context.Context) error {
	defer r.lockRepository()()
	if !r.Current() {
		return &Error{Code: CodeRepositoryClosed}
	}
	_, err := r.network(ctx, "submodule", "update", "--init", "--recursive")
	return err
}
