package diff

import (
	"fmt"
	"strings"
)

// Ways to look past blanks.
const (
	SpaceEnd    = "end"    // at the end of a line
	SpaceAmount = "amount" // how many there are
	SpaceAll    = "all"    // whether there are any
)

// CheckSpace reports a way there is not.
func CheckSpace(s string) error {
	switch s {
	case "", SpaceEnd, SpaceAmount, SpaceAll:
		return nil
	}
	return fmt.Errorf("space %q is not end, amount or all", s)
}

// key returns the part of a line that is compared.
func key(line, space string) string {
	switch space {
	case SpaceEnd:
		return strings.TrimRight(line, " \t\r")
	case SpaceAmount:
		out := strings.Join(strings.Fields(line), " ")
		if line != "" && strings.IndexByte(" \t", line[0]) >= 0 {
			return " " + out
		}
		return out
	case SpaceAll:
		return strings.Join(strings.Fields(line), "")
	}
	return line
}
