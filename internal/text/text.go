// Package text reads files as lines. How the lines end, whether the last one
// does, and a mark at the start of the file are kept apart from the lines, so
// that a file whose line ends were changed still has the same lines.
package text

import (
	"bytes"
	"errors"
	"strings"
)

// Line ends.
const (
	LF   = "\n"
	CRLF = "\r\n"
)

// MaxSize is the size of the largest file that is read.
const MaxSize = 32 << 20

// Mistakes of Read.
var (
	ErrBinary = errors.New("the file is not text")
	ErrLarge  = errors.New("the file is larger than 32 MiB")
)

const mark = "\ufeff"

// Text is the content of a file.
type Text struct {
	Lines []string
	// End is how the lines end, or "" if no line does. If a file mixes both
	// ways it is LF, and the carriage returns stay in the lines.
	End string
	// Open says that the last line has no end.
	Open bool
	// Mark says that the file starts with a byte order mark.
	Mark bool
}

// Read cuts a file into lines.
func Read(data []byte) (Text, error) {
	if len(data) > MaxSize {
		return Text{}, ErrLarge
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return Text{}, ErrBinary
	}
	return Of(string(data)), nil
}

// Of cuts a string into lines.
func Of(s string) Text {
	var t Text
	s, t.Mark = strings.CutPrefix(s, mark)
	if s == "" {
		return t
	}
	if n := strings.Count(s, LF); n > 0 {
		t.End = LF
		if strings.Count(s, CRLF) == n {
			t.End = CRLF
		}
	}
	if t.End == "" {
		t.Lines, t.Open = []string{s}, true
		return t
	}
	t.Lines = strings.Split(s, t.End)
	if last := len(t.Lines) - 1; t.Lines[last] == "" {
		t.Lines = t.Lines[:last]
	} else {
		t.Open = true
	}
	return t
}

// Mixed says whether some lines end in one way and some in the other.
func (t Text) Mixed() bool {
	if t.End != LF {
		return false
	}
	for _, l := range t.Lines {
		if strings.HasSuffix(l, "\r") {
			return true
		}
	}
	return false
}

// String puts the file together again.
func (t Text) String() string {
	var b strings.Builder
	if t.Mark {
		b.WriteString(mark)
	}
	end := t.End
	if end == "" {
		end = LF
	}
	for i, l := range t.Lines {
		b.WriteString(l)
		if i < len(t.Lines)-1 || !t.Open {
			b.WriteString(end)
		}
	}
	return b.String()
}

// With returns a text of other lines in the form of this one.
func (t Text) With(lines []string) Text {
	t.Lines = lines
	return t
}
