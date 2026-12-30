## Summary

Explain the problem or limitation in the prior code and why you chose this design.

## Design and architecture checklist

- [ ] **Declarative catalog**: `catalog/*.json` entities pass `go run ./cmd/doom-dev lint .` and sync via
  `go run ./cmd/doom-dev build .`.
- [ ] **Portability**: Zero personal paths committed, using `__RESOLUTION__`, `__REFRESH_RATE__`, and `__SOUNDFONT__`.
- [ ] **Destructive safety**: Config and entity writes use atomic rename and timestamped backups (`.bak.<timestamp>`).
- [ ] **Line limits**: Go code stays within 120 columns and Go comments wrap within 80 columns.
- [ ] **Engine selection**: Engine choices, compatibility levels, and DeHackEd load orders follow curation rules.

## Verification

- [ ] Ran `make format-check` (or `gofmt -s -w .`).
- [ ] Ran `make tidy-check` (`go.mod` and `go.sum` verified).
- [ ] Ran `make lint` (`golangci-lint`, or `go vet` and `revive` fallback, pass with zero warnings).
- [ ] Ran `make check` (unit tests with `-race` and `-shuffle=on`, catalog lint, doc parity, and path audit).
- [ ] Synchronized user docs (`README.md`, `docs/`, `skills/`) with `CONTRIBUTING.md`, `AGENTS.md`, `.agents/`, and `llms.txt`.
