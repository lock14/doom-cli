## Summary

Explain the problem or limitation in the prior code and why you chose this design.

## Design and architecture checklist

- [ ] **Declarative catalog**: Curated presets and engines live in `catalog/*.json`, pass `doom wads lint`, and
  synchronize into `docs/reference.md` via `doom wads build`.
- [ ] **Portability and path invariants**: Zero hardcoded usernames or personal paths committed; `__RESOLUTION__`,
  `__REFRESH_RATE__`, and `__SOUNDFONT__` placeholders used in engine configuration templates.
- [ ] **Destructive safety**: Configuration and entity writes use atomic rename and timestamped backups (`.bak.<timestamp>`).
- [ ] **Strict line length**: Code complies with the 120-character maximum line length limit.
- [ ] **Engine selection**: Engine choices, compatibility levels, and DeHackEd load orders follow project curation rules.

## Verification

- [ ] Ran `make format-check` (or `gofmt -s -w .`).
- [ ] Ran `make tidy-check` (`go.mod` and `go.sum` verified).
- [ ] Ran `make lint` (`go vet` and `revive` pass with zero warnings).
- [ ] Ran `make check` (unit tests with `-race` and `-shuffle=on`, catalog lint, doc parity, and path audit).
- [ ] Synchronized user docs (`README.md`, `docs/`, `skills/doom-cli/SKILL.md`) with contributor and agent files
  (`CONTRIBUTING.md`, `AGENTS.md`, `.agents/`, and `llms.txt`).
