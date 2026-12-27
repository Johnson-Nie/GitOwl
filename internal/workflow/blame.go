package workflow

import (
	"bytes"
	"context"
	"strconv"
	"strings"
	"time"
)

// CodeBlameTooLarge marks blame output larger than MaxPatchBytes.
const CodeBlameTooLarge Code = "BlameTooLarge"

// BlameLine is one line annotated by git blame.
type BlameLine struct {
	Hash   string
	Author string
	Date   string
	Line   int
	Text   string
}

// Short returns the 7-character commit hash prefix.
func (b BlameLine) Short() string {
	return short(b.Hash)
}

// Blame reads line-by-line blame annotations for path in the working tree.
func (r *Repository) Blame(ctx context.Context, path string) ([]BlameLine, error) {
	if !r.Current() {
		return nil, &Error{Code: CodeRepositoryClosed}
	}
	if _, err := r.insidePath(path); err != nil {
		return nil, err
	}
	out, truncated, _, err := r.app.git.RunLimitStatus(ctx, r.root, MaxPatchBytes, nil,
		"blame", "--line-porcelain", "--", path)
	if err != nil {
		return nil, gitFailure(err)
	}
	if truncated {
		return nil, &Error{Code: CodeBlameTooLarge, Detail: path}
	}
	return parseBlamePorcelain(out), nil
}

func parseBlamePorcelain(out []byte) []BlameLine {
	var lines []BlameLine
	var cur BlameLine
	inHeader := true
	for raw := range bytes.Lines(out) {
		line := strings.TrimSuffix(string(raw), "\n")
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, "\t") {
			cur.Text = line[1:]
			lines = append(lines, cur)
			cur = BlameLine{}
			inHeader = true
			continue
		}
		if inHeader {
			fields := strings.Fields(line)
			if len(fields) >= 3 && len(fields[0]) >= 40 {
				cur.Hash = fields[0]
				if n, err := strconv.Atoi(fields[2]); err == nil {
					cur.Line = n
				}
				inHeader = false
			}
			continue
		}
		switch {
		case strings.HasPrefix(line, "author "):
			cur.Author = strings.TrimPrefix(line, "author ")
		case strings.HasPrefix(line, "author-time "):
			ts := strings.TrimPrefix(line, "author-time ")
			if sec, err := strconv.ParseInt(ts, 10, 64); err == nil {
				cur.Date = time.Unix(sec, 0).Format("2006-01-02")
			}
		}
	}
	return lines
}
