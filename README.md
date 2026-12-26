<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="seamline" width="430">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/betulaydurmuss/seamline/actions/workflows/ci.yml"><img src="https://github.com/betulaydurmuss/seamline/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="https://github.com/betulaydurmuss/seamline/actions/workflows/codeql.yml"><img src="https://github.com/betulaydurmuss/seamline/actions/workflows/codeql.yml/badge.svg" alt="codeql"></a>
  <img src="https://img.shields.io/badge/go-1.25-2c4f8f" alt="Go 1.25">
  <img src="https://img.shields.io/badge/license-MIT-2c4f8f" alt="MIT license">
</p>

seamline merges two versions of a text that come from the same base. Where they do
not fit it does not only put markers into the file: it says what the conflict is
about, settles those for which there is a good reason, and gives that reason. What
is left you decide in a panel, with undo, and without a marker in sight.

When everything fits it looks once more, for merges that broke something without
a conflict.

It is one binary without dependencies, with its own diff and merge. It works on
files, on whole directories, and on a git repository that stopped in a merge, a
rebase or a cherry-pick.

![A file with settled conflicts and an open one: the seam beside the text parts where the two sides do not fit](docs/screenshots/merge.png)

## Try it

```sh
go install github.com/betulaydurmuss/seamline/cmd/seamline@latest
seamline serve
```

or take a binary from the [releases](https://github.com/betulaydurmuss/seamline/releases).
The panel opens on <http://127.0.0.1:8777> with an example. When git tells you to
fix conflicts, work on your own:

```sh
seamline serve -repo .
```

## Reasons

Two branches touched the same lines of a file. One raised a version, the other
raised it less and added a replica. For git this is a conflict:

```
service: shop
<<<<<<< ours
image: shop:2.5.0
replicas: 2
=======
image: shop:2.4.1
replicas: 3
>>>>>>> theirs
```

```sh
seamline merge ours base theirs -auto likely
```

```
service: shop
image: shop:2.5.0
replicas: 3
```

and on the standard error, why:

```
ours
Changed: conflict 1. Conflicts left: 0.

LINE  STATE  WHAT                         ADVICE
2     SL131  Both sides raised a version  
```

Rules have a level. `sure` ones lose nothing that either side meant, such as a
side that only indented the lines anew, and run by default. `likely` ones do what
most people would do: they join lists of imports, carry a rename into the lines of
the other side, or combine changes to different words of a line. They run when you
ask for them. `ask` ones are only offered in the panel. `seamline rules` lists them
all, and each comes with an example.

![Rules with their examples](docs/screenshots/rules.png)

## Merges that break quietly

One side renames a function, the other calls it in new lines somewhere else. No
line was changed twice, so there is no conflict, and the build fails. The checks
look for this and for brackets that lost their partner, lines and JSON keys that
both sides added, and JSON or Go files that cannot be read any more:

```sh
seamline check ours base theirs result
```

![A key that both sides added at different places](docs/screenshots/result.png)

## As the merge driver of git

`seamline setup` prints what lets git call it for every file.
Conflicts that are settled for sure do not come up any more, the others look as
before, and what the checks found is printed during the merge.

## Commands

| Command | What it does |
| --- | --- |
| `seamline merge OURS BASE THEIRS` | the merged file; exits 1 if conflicts are left |
| `seamline fix FILE` | settles conflicts in a file that already has markers; `-w` writes it back |
| `seamline tree OURS BASE THEIRS` | merges directories, with files that were added, removed and renamed |
| `seamline diff OLD NEW` | a patch, or `-format side` for two columns |
| `seamline check OURS BASE THEIRS RESULT` | what a merge broke without a conflict |
| `seamline rules` | the rules and the checks |
| `seamline setup`, `seamline driver` | for git |
| `seamline serve [FILE \| OURS BASE THEIRS]` | the panel, for an example, a repository, files or directories |

Conflicts can be written as `-style merge`, `diff3` (the default) or `zdiff3`, and
compared with `-algorithm histogram` (the default), `patience` or `myers`. Reports
also come as `-format markdown` and `-format json`.

Line ends, a missing last line end and a byte order mark are merged on their own.
If one side turned a file into CRLF and the other changed a line, both happens and
nothing collides.

## The panel

| | |
| --- | --- |
| ![Every file of a merge as a seam](docs/screenshots/files.png) | ![Two versions side by side](docs/screenshots/diff.png) |

Every file is one seam: patches show who changed what, a slit is an open conflict,
crossed stitches are a settled one. `j` and `k` go from conflict to conflict, `1`,
`2` and `3` take ours, theirs or both. Changes that did not collide can be refused,
too. Compare shows any two versions, Try takes text that you paste.

Save writes to the files in conflict, and refuses if one was changed since the
panel was started. Adding them with `git add` is up to you.

`seamline serve` listens on loopback. Any other address needs `-listen-any` and a
token (`-token` or `SEAMLINE_TOKEN`). `deploy/docker-compose.yml` runs the example
in a container.

## Limits

- It reads lines and words, not programs. The rules and checks are good guesses
  with a reason; tests know more.
- A list whose order matters can look like one whose order does not. That is why
  joining lists is `likely` and not `sure`.
- Files that are not UTF-8 or ASCII text are merged line by line as bytes on the
  command line, but the panel cannot show them properly. Files with zero bytes,
  such as UTF-16, can only be taken as a whole.
- The merge itself agrees with `git merge-file`, on random files in 1046 of 1080
  cases to the letter. The others mostly differ in which of several equal lines a
  change is put beside.
- `tree` finds a renamed file if at least 60% of it stayed the same. It does not
  follow renamed directories: a new file in the old one stays there.

How it is built: [docs/architecture.md](docs/architecture.md).

## License

[MIT](LICENSE)
