package text

// Blend merges the form of three versions: what one side changed is taken.
// The result has no lines yet. If both sides changed the line ends to
// something else than the base has, they agree, as there are only two.
func Blend(base, ours, theirs Text) Text {
	return Text{
		End:  ends(base.End, ours.End, theirs.End),
		Open: either(base.Open, ours.Open, theirs.Open),
		Mark: either(base.Mark, ours.Mark, theirs.Mark),
	}
}

func either(base, ours, theirs bool) bool {
	if ours != base {
		return ours
	}
	return theirs
}

// ends leaves out versions that have no line end to show.
func ends(base, ours, theirs string) string {
	if base == "" {
		base = ours
	}
	if ours != "" && ours != base || theirs == "" {
		return ours
	}
	return theirs
}
