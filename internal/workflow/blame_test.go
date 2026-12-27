package workflow

import (
	"context"
	"path/filepath"
	"testing"
)

func TestBlameParsesPorcelain(t *testing.T) {
	e := newEnv(t)
	dir := e.repo()
	write(t, filepath.Join(dir, "app.txt"), "first\n")
	e.commit(dir, "First line")
	write(t, filepath.Join(dir, "app.txt"), "first\nsecond\n")
	e.commit(dir, "Second line")
	repo, _ := e.open(dir)

	lines, err := repo.Blame(context.Background(), "app.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("got %d blame lines: %+v", len(lines), lines)
	}
	if lines[0].Line != 1 || lines[0].Text != "first" || lines[0].Short() == "" || lines[0].Date == "" {
		t.Fatalf("line 1: %+v", lines[0])
	}
	if lines[1].Line != 2 || lines[1].Text != "second" || lines[1].Hash == lines[0].Hash {
		t.Fatalf("line 2: %+v", lines[1])
	}
}
