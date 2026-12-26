# Contributing

Thank you for wanting to help.

- Keep to the standard library; seamline has no dependencies and should stay that
  way.
- Run `gofmt`, `make lint` and `make test` before sending a change. There are fuzz
  tests for comparing and merging:
  `go test ./internal/merge -fuzz=FuzzMerge -fuzztime=1m`.
- A new rule needs an example, which a test runs, and cases that look alike but
  must be left alone. Call it `sure` only if nothing that either side meant can be
  lost.
- A new check needs a merge that it finds and one that it does not.
- Names and addresses in code, tests and documents are made up or come from the
  documentation ranges, such as example.com and 192.0.2.0/24.

Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
