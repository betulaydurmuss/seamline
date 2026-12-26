// Package demo has a small project that two people changed at once, to try
// the panel with.
package demo

import (
	_ "embed" // for the files
	"strings"

	"github.com/betulaydurmuss/seamline/internal/session"
	"github.com/betulaydurmuss/seamline/internal/tree"
)

//go:embed demo.txt
var source string

// Files returns the three versions of the project. The source has them in
// one text, each file under a line such as "-- base prices.go --".
func Files() (base, ours, theirs tree.Files) {
	all := map[string]tree.Files{"base": {}, "ours": {}, "theirs": {}}
	var side, path string
	var lines strings.Builder
	keep := func() {
		if path != "" {
			all[side][path] = tree.File{Data: []byte(lines.String())}
		}
		lines.Reset()
	}
	for l := range strings.Lines(source) {
		if head, ok := strings.CutPrefix(l, "-- "); ok {
			keep()
			side, path, _ = strings.Cut(strings.TrimSuffix(strings.TrimSpace(head), " --"), " ")
			continue
		}
		lines.WriteString(l)
	}
	keep()
	for side, dots := range map[string]string{"base": "\x00...", "ours": "\x00.:.", "theirs": "\x00:.:"} {
		all[side]["logo.bin"] = tree.File{Data: []byte(dots)}
	}
	return all["base"], all["ours"], all["theirs"]
}

// Session starts a merge of the project that is written nowhere.
func Session() *session.Session {
	base, ours, theirs := Files()
	s := session.New("tailor shop", session.Names{Base: "base", Ours: "main", Theirs: "spring-prices"}, session.FromTree(tree.Merge(base, ours, theirs, "")))
	s.Hint = "This is an example. Nothing you do here is written to a file."
	return s
}
