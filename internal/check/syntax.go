package check

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"path"
	"strings"
)

func init() {
	note(Note{ID: "SL305", Title: "The file cannot be read any more", Why: "Both sides are valid JSON or Go, the result is not.", find: broken})
	note(Note{ID: "SL306", Title: "A JSON object has a key twice", Why: "Both sides added the same key. Most programs take the last one without a word.", find: keys})
}

// mistake is a place where a file cannot be read.
type mistake struct {
	line int
	msg  string
}

func read(name, src string) *mistake {
	switch path.Ext(name) {
	case ".json":
		var v any
		err := json.Unmarshal([]byte(src), &v)
		if err == nil {
			return nil
		}
		at := len(src)
		if se := new(json.SyntaxError); errors.As(err, &se) {
			at = min(int(se.Offset), len(src))
		}
		return &mistake{1 + strings.Count(strings.TrimRight(src[:at], "\n"), "\n"), err.Error()}
	case ".go":
		_, err := parser.ParseFile(token.NewFileSet(), "", src, parser.SkipObjectResolution)
		if err == nil {
			return nil
		}
		if list := (scanner.ErrorList)(nil); errors.As(err, &list) && len(list) > 0 {
			return &mistake{max(1, list[0].Pos.Line), list[0].Msg}
		}
		return &mistake{1, err.Error()}
	}
	return nil
}

func broken(f *file) []Finding {
	m := read(f.name, f.result.String())
	if m == nil || read(f.name, f.Ours.String()) != nil || read(f.name, f.Theirs.String()) != nil {
		return nil
	}
	return []Finding{{Line: m.line, Text: "both sides can be read, this cannot: " + m.msg}}
}

// repeated returns the keys that an object of a JSON text has twice, with
// their lines.
func repeated(src string) map[string]int {
	d := json.NewDecoder(strings.NewReader(src))
	d.UseNumber()
	out := map[string]int{}
	type level struct {
		object, value bool // value: a key was read, its value comes next
		seen          map[string]bool
		path          string
		key           string
	}
	stack := []*level{{}}
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			return nil
		}
		top := stack[len(stack)-1]
		if tok == json.Delim('}') || tok == json.Delim(']') {
			stack = stack[:len(stack)-1]
			continue
		}
		if s, ok := tok.(string); ok && top.object && !top.value {
			where := top.path + "." + s
			if top.seen[s] {
				out[where[1:]] = 1 + strings.Count(src[:d.InputOffset()], "\n")
			}
			top.seen[s], top.key, top.value = true, s, true
			continue
		}
		top.value = false
		if delim, ok := tok.(json.Delim); ok {
			stack = append(stack, &level{object: delim == '{', seen: map[string]bool{}, path: top.path + "." + top.key})
		}
	}
}

func keys(f *file) []Finding {
	if path.Ext(f.name) != ".json" {
		return nil
	}
	ours, theirs := repeated(f.Ours.String()), repeated(f.Theirs.String())
	var out []Finding
	for k, line := range repeated(f.result.String()) {
		if ours[k] == 0 && theirs[k] == 0 {
			out = append(out, Finding{Line: line, Text: fmt.Sprintf("the key %s is here twice", strings.TrimLeft(k, "."))})
		}
	}
	return out
}
