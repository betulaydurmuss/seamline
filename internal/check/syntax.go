package check

import (
	"encoding/json"
	"errors"
	"go/parser"
	"go/scanner"
	"go/token"
	"path"
	"strings"
)

func init() {
	note(Note{ID: "SL305", Title: "The file cannot be read any more", Why: "Both sides are valid JSON or Go, the result is not.", find: broken})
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
