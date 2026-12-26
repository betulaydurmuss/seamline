package text

import (
	"errors"
	"slices"
	"testing"
)

func TestOf(t *testing.T) {
	for src, want := range map[string]Text{
		"":                {},
		"\n":              {Lines: []string{""}, End: LF},
		"a":               {Lines: []string{"a"}, Open: true},
		"a\nb\n":          {Lines: []string{"a", "b"}, End: LF},
		"a\r\nb":          {Lines: []string{"a", "b"}, End: CRLF, Open: true},
		"a\r\nb\n":        {Lines: []string{"a\r", "b"}, End: LF},
		"\ufeffa\r\n\r\n": {Lines: []string{"a", ""}, End: CRLF, Mark: true},
		"\ufeff":          {Mark: true},
	} {
		got := Of(src)
		if !slices.Equal(got.Lines, want.Lines) || got.End != want.End || got.Open != want.Open || got.Mark != want.Mark {
			t.Errorf("%q: %+v", src, got)
		}
		if got.String() != src {
			t.Errorf("%q came back as %q", src, got.String())
		}
	}
	if !Of("a\r\nb\n").Mixed() || Of("a\r\nb\r\n").Mixed() || Of("a\n").Mixed() {
		t.Error("mixed line ends")
	}
}

func TestRead(t *testing.T) {
	if _, err := Read([]byte("a\x00b")); !errors.Is(err, ErrBinary) {
		t.Error(err)
	}
	if _, err := Read(make([]byte, MaxSize+1)); !errors.Is(err, ErrLarge) {
		t.Error(err)
	}
	if got, err := Read([]byte("x\n")); err != nil || got.With([]string{"y", "z"}).String() != "y\nz\n" {
		t.Error(got, err)
	}
}

func TestBlend(t *testing.T) {
	for _, c := range [][4]string{
		{"a\n", "a\r\n", "a\n", "x\r\n"},
		{"a\n", "a\n", "a\r\n", "x\r\n"},
		{"a\r\n", "a\n", "a\r\n", "x\n"},
		{"a\n", "a", "a\n", "x"},
		{"a", "a", "a\n", "x\n"},
		{"", "a\r\n", "", "x\r\n"},
		{"a\r\n", "a", "a\r\nb\r\n", "x"},
		{"\ufeffa\n", "a\n", "\ufeffa\n", "x\n"},
	} {
		if got := Blend(Of(c[0]), Of(c[1]), Of(c[2])).With([]string{"x"}).String(); got != c[3] {
			t.Errorf("%q: %q", c, got)
		}
	}
}
