package demo

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/session"
)

func TestSession(t *testing.T) {
	s := Session()
	if n, err := s.Auto("", resolve.Likely); err != nil || n < 6 {
		t.Error(n, err)
	}
	rules := map[string]bool{}
	for _, e := range s.Log() {
		rules[e.Rule] = true
	}
	for _, id := range []string{"SL113", "SL121", "SL122", "SL131"} {
		if !rules[id] {
			t.Errorf("no example of %s in %v", id, rules)
		}
	}
	for _, f := range s.Overview().Files {
		v, err := s.View(f.Path)
		if err != nil {
			t.Fatal(err)
		}
		out, _, err := s.Result(f.Path)
		t.Log(f.Path, f.Note, f.Seam, f.Open, "of", f.Conflicts, v.Checks, err)
		if f.Open > 0 && !f.Whole {
			t.Log(out.String())
		}
		if f.Whole {
			if err := s.Pick(f.Path, 0, session.Pick{Take: session.Theirs}); err != nil {
				t.Error(err)
			}
		}
	}
	if v, err := s.View("stock.go"); err != nil || len(v.Checks) != 1 || !strings.Contains(v.Checks[0].Text, "uses Has here") {
		t.Error("no example of a quiet break", err)
	}
	if v, err := s.View("shop.json"); err != nil || len(v.Checks) != 1 || v.Checks[0].Rule != "SL306" {
		t.Error("no example of a key that is there twice", v.Checks, err)
	}
}
