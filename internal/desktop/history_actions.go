package desktop

// commitLabels returns the branch and tag pills a commit row shows, from the
// branch panel's real refs: local branches whose tip is this commit,
// remote-tracking branches, and tags.
type commitLabel struct {
	name   string
	remote bool
	tag    bool
	// current marks the checked-out local branch, the design's accent pill.
	current bool
}

func (u *UI) commitLabels(hash string) []commitLabel {
	var out []commitLabel
	for _, b := range u.br.data.Local {
		if b.Head == hash {
			out = append(out, commitLabel{name: b.Name, current: b.Current})
		}
	}
	for _, b := range u.br.data.Remote {
		if b.Head == hash {
			out = append(out, commitLabel{name: b.Name, remote: true})
		}
	}
	for _, t := range u.chrome.navTagRefs {
		if t.Hash == hash {
			out = append(out, commitLabel{name: t.Name, tag: true})
		}
	}
	return out
}
