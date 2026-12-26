# Security policy

## Reporting

Please report problems in private through
[GitHub security advisories](https://github.com/betulaydurmuss/seamline/security/advisories/new).
You will get an answer within a week. The newest release is supported.

## What it touches

- Commands write only where `-o`, `-w` or `-out` says. The exception is `driver`,
  which writes to the file that git hands it. `tree -out` takes only a new or
  empty directory.
- `serve` writes when Save is pressed: to the files in conflict of the repository
  given with `-repo`, to the marked file it was started with, or to `-out`. A file
  that was changed since the start is left alone. Taking a side that removed a
  file removes it from the working tree.
- With `-repo` it runs `git` to read the versions. It switches the file system
  monitor off, since that is a program a repository can name, and never adds or
  commits anything.
- Directories are read without following links. The sizes of files, directories
  and requests are limited.
- It opens no connection of its own.

## The panel

- It listens on 127.0.0.1:8777 by default. Any other address needs `-listen-any`
  and a token (`-token` or `SEAMLINE_TOKEN`), which is compared in constant time.
- Without a token, requests are only answered under a loopback name, and requests
  from other sites are refused.
- It is served with a strict Content Security Policy: no inline script, no inline
  style, no outside origin. The text of files is only ever shown as text.
- Everybody who has the token works on the same merge, and can save it.
