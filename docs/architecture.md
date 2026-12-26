# Architecture

```
text ──> diff ──> merge ──┬──> resolve ──┐
                          ├──> check ────┼──> session ──> server
         tree, repo ──────┘              └──> report ───> commands
```

| Package | Job |
| --- | --- |
| `internal/text` | files as lines; line ends, a missing last one and byte order marks apart |
| `internal/diff` | what changed between two texts: three methods, words, moved blocks, patches |
| `internal/merge` | three versions as chunks; writes and reads conflicts with markers |
| `internal/resolve` | rules that settle conflicts, each with a reason and an example |
| `internal/check` | what a merge broke without a conflict |
| `internal/tree` | three directories: files added, removed and renamed |
| `internal/repo` | reads the conflicts of a git repository |
| `internal/session` | the decisions about a merge, undo, and saving |
| `internal/demo` | the example project of the panel |
| `internal/report` | tables, Markdown, JSON and patches for the command line |
| `internal/server` | API and panel |

## Comparing

Lines become numbers first, so that comparing two of them costs nothing. What is
equal at both ends is left out.

- `histogram`, the default, looks for the block that both texts have whose lines
  are the rarest, and goes on before and behind it. Braces and empty lines are
  everywhere, so they do not tie together what does not belong together.
- `patience` takes lines that each text has once as fixed.
- `myers` finds the shortest list of changes, with memory for two rows. Texts
  that have next to nothing in common make it stop at a split that is good
  enough. The other two hand over to it where they find nothing to hold on to.

Many results are equally short. If a function was added, the brace before it and
its own brace can both be the new one. `slide` moves such a block to where
cutting the text hurts least: at the edge of a block, behind an empty line. It
also parts a changed line from a block that was added right behind it. That
avoids a common sort of conflict, where two sides changed one line and each added
a function below.

## Merging

Both sides are compared with the base. Edits of the two sides that overlap or
touch are one chunk. A chunk belongs to one side, to both if they did the same,
or it is a conflict. The chunks hold every line of every version exactly once; a
fuzz test holds that, and that swapping the sides changes nothing but the names.

Line ends, the end of the last line and a byte order mark are merged apart from
the lines. If one side turned a file into CRLF and the other changed a line, that
is no conflict.

Files with markers are read into the same chunks. If the base is not in the file,
the conflict is marked as blind, and rules that need the base leave it alone.

## Rules

A rule gets a conflict and returns lines or nothing. Its level says how far it can
be trusted: `sure` ones run by default, `likely` ones when asked, `ask` ones are
only offered. The rules are tried in the order of their level and number.

Some look around. A rename only counts if the old name is gone from the whole
file. A list is only sorted if it was sorted on both sides, together with the
lines around the conflict.

## Checks

Checks run when nothing is open. They compare the result with both sides: brackets
that add up on each side but not in the result, a name that one side took away and
the other uses, a key that is there twice. What was wrong before is not reported.

## The session

Every decision is a step that can be undone. A file remembers what was on the disk
when the session started; saving compares that first and then replaces the file as
a whole. Files from git keep the line ends they have in the working tree.
