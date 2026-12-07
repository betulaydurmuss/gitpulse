# Contributing

Issues and pull requests are welcome.

- Keep to the standard library; gitpulse has no dependencies and should stay
  that way.
- Run `go test ./...` and `golangci-lint run` before opening a pull request.
- A new measure belongs in `internal/analyze` with a test built from a small
  hand-written history, and should show up in the demo history so the panel
  can be checked without a real repository.
- The panel is plain HTML, CSS and JavaScript under `internal/server/ui`.
  The content security policy forbids inline scripts and styles, so set
  sizes through `data-*` attributes and the CSSOM.
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/).
