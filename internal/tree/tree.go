// Package tree merges whole directories: files that were added, removed and
// renamed as well as those that were changed.
package tree

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/text"
)

// File is the content of a file.
type File struct {
	Data []byte
	Exec bool
}

// Files are those of a directory by their paths, parted by slashes.
type Files map[string]File

// Status says what became of a file.
type Status string

// Statuses.
const (
	Same     Status = "same"
	Ours     Status = "ours"
	Theirs   Status = "theirs"
	Both     Status = "both" // the same change on both sides
	Merged   Status = "merged"
	Conflict Status = "conflict"
)

// Item is a file of the result.
type Item struct {
	Path   string `json:"path"`
	Status Status `json:"status"`
	// Note says what happened in words.
	Note string `json:"note"`
	// From is the path in the base if it was another.
	From string `json:"from,omitempty"`
	// Gone says that the result does not have the file.
	Gone bool `json:"gone,omitempty"`
	// Merge is there if the lines were merged.
	Merge *merge.Merge `json:"-"`
	// File is the result otherwise. In a conflict it is ours, or theirs if
	// ours has none.
	File File `json:"-"`
	// Versions are what there is to choose from if a file cannot be merged
	// line by line; one that is nil was removed.
	Versions *Versions `json:"-"`
}

// Versions are the files that a conflict is about.
type Versions struct{ Base, Ours, Theirs *File }

type merger struct {
	base, ours, theirs Files
	algorithm          string
	out                []Item
}

// Merge merges three directories.
func Merge(base, ours, theirs Files, algorithm string) []Item {
	m := &merger{base, ours, theirs, algorithm, nil}
	us, them := Renames(base, ours), Renames(base, theirs)
	took := map[string]bool{} // paths of the sides that belong to a file of the base
	for _, p := range paths(base) {
		o, t := follow(p, us, ours), follow(p, them, theirs)
		took["o"+o], took["t"+t] = true, true
		m.old(p, o, t)
	}
	for _, p := range paths(ours) {
		if !took["o"+p] {
			_, also := theirs[p]
			m.added(p, also && !took["t"+p])
		}
	}
	for _, p := range paths(theirs) {
		if _, also := ours[p]; !took["t"+p] && (!also || took["o"+p]) {
			m.put(Item{Path: p, Status: Theirs, Note: "added by theirs", File: theirs[p]})
		}
	}
	slices.SortStableFunc(m.out, func(a, b Item) int { return cmp.Compare(a.Path, b.Path) })
	clashes(m.out)
	return m.out
}

func paths(f Files) []string {
	out := make([]string, 0, len(f))
	for p := range f {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

func follow(p string, renames map[string]string, side Files) string {
	if _, ok := side[p]; ok {
		return p
	}
	return renames[p]
}

func (m *merger) put(i Item) { m.out = append(m.out, i) }

func same(a, b File) bool { return a.Exec == b.Exec && bytes.Equal(a.Data, b.Data) }

// old merges a file of the base. The other two paths are empty where the
// side removed it.
func (m *merger) old(p, o, t string) {
	base := m.base[p]
	ours, theirs := m.ours[o], m.theirs[t]
	i := Item{Path: p}
	switch {
	case o == "" && t == "":
		i.Status, i.Gone, i.Note = Both, true, "removed by both sides"
	case o == "" && same(base, theirs) && t == p:
		i.Status, i.Gone, i.Note = Ours, true, "removed by ours"
	case t == "" && same(base, ours) && o == p:
		i.Status, i.Gone, i.Note = Theirs, true, "removed by theirs"
	case o == "":
		i.Path, i.Status, i.File, i.Note = t, Conflict, theirs, "removed by ours, "+did(p, t)+" by theirs"
		i.Versions = &Versions{&base, nil, &theirs}
	case t == "":
		i.Path, i.Status, i.File, i.Note = o, Conflict, ours, "removed by theirs, "+did(p, o)+" by ours"
		i.Versions = &Versions{&base, &ours, nil}
	default:
		m.content(&i, base, ours, theirs)
		m.name(&i, p, o, t)
	}
	if i.Path != p {
		i.From = p
	}
	m.put(i)
}

func did(from, to string) string {
	if from != to {
		return "renamed"
	}
	return "changed"
}

// content merges what is in a file.
func (m *merger) content(i *Item, base, ours, theirs File) {
	switch {
	case same(ours, theirs) && same(ours, base):
		i.Status, i.File, i.Note = Same, base, "not changed"
	case same(ours, theirs):
		i.Status, i.File, i.Note = Both, ours, "changed by both sides in the same way"
	case same(theirs, base):
		i.Status, i.File, i.Note = Ours, ours, "changed by ours"
	case same(ours, base):
		i.Status, i.File, i.Note = Theirs, theirs, "changed by theirs"
	default:
		i.File = File{ours.Data, ours.Exec}
		if ours.Exec == base.Exec {
			i.File.Exec = theirs.Exec
		}
		m.lines(i, base, ours, theirs)
	}
}

func (m *merger) lines(i *Item, base, ours, theirs File) {
	b, err0 := text.Read(base.Data)
	o, err1 := text.Read(ours.Data)
	t, err2 := text.Read(theirs.Data)
	if err0 != nil || err1 != nil || err2 != nil {
		i.Status, i.Note, i.Versions = Conflict, "changed by both sides, and it is not text", &Versions{&base, &ours, &theirs}
		return
	}
	i.Merge = merge.Three(b, o, t, m.algorithm)
	i.Status, i.Note = Merged, "changed by both sides at different places"
	if len(i.Merge.Conflicts()) > 0 {
		i.Status, i.Note = Conflict, "changed by both sides at the same places"
	}
}

// name decides the path of a file that is on both sides.
func (m *merger) name(i *Item, p, o, t string) {
	if o == p && t == p {
		return
	}
	i.Note = strings.TrimPrefix(i.Note+", ", "not changed, ")
	switch {
	case o == t:
		i.Path, i.Note = o, i.Note+"renamed by both sides"
	case t == p:
		i.Path, i.Note = o, i.Note+"renamed by ours"
	case o == p:
		i.Path, i.Note = t, i.Note+"renamed by theirs"
	default:
		i.Path, i.Status, i.Note = o, Conflict, i.Note+"renamed to "+o+" by ours and to "+t+" by theirs"
		return
	}
	if i.Status == Same {
		i.Status = map[bool]Status{true: Both, false: Ours}[o == t]
		if o == p {
			i.Status = Theirs
		}
	}
}

// added takes a new file of ours, which theirs may have as well.
func (m *merger) added(p string, both bool) {
	ours, theirs := m.ours[p], m.theirs[p]
	i := Item{Path: p, Status: Ours, Note: "added by ours", File: ours}
	switch {
	case !both:
	case same(ours, theirs):
		i.Status, i.Note = Both, "added by both sides"
	default:
		m.lines(&i, File{}, ours, theirs)
		i.Note = "added by both sides with different content"
		if i.Versions != nil {
			i.Versions.Base = nil
		}
	}
	m.put(i)
}

// clashes finds files that want the same place.
func clashes(items []Item) {
	dirs, files := map[string]bool{}, map[string]int{}
	for _, i := range items {
		if !i.Gone {
			for at, r := range i.Path {
				if r == '/' {
					dirs[i.Path[:at]] = true
				}
			}
		}
	}
	for n := range items {
		i := &items[n]
		if i.Gone {
			continue
		}
		switch {
		case dirs[i.Path]:
			i.Status, i.Note = Conflict, i.Note+"; the result has a directory of this name as well"
		case files[i.Path] > 0:
			i.Status, i.Note = Conflict, i.Note+"; the result has another file of this name as well"
		default:
			files[i.Path]++
			continue
		}
		for i.From = i.Path; dirs[i.Path] || files[i.Path] > 0; {
			i.Path += "~"
		}
		files[i.Path]++
	}
}
