---
trigger: glob
description: "Repository documentation contracts, technical-writing skill integration, and parity verification."
globs: "**/*.md, llms.txt, .github/**/*, .tw-lint.yaml"
---

# Documentation contracts and technical writing synergy

Follow these repository contracts whenever editing Markdown documentation (`README.md`, `CONTRIBUTING.md`, `AGENTS.md`,
`SECURITY.md`, `.agents/**/*.md`, `skills/**/*.md`), `llms.txt`, GitHub templates and workflows (`.github/**/*`), Go
comments, commit messages, or pull request descriptions.

## Technical writing skill and deterministic linting

*   **Delegate general writing rules**: When the `technical-writing` skill from
    [lock14/agent-skills](https://github.com/lock14/agent-skills) is available, use it as the primary authority for
    Diátaxis structure, dual representation, non-accretion edits, typography, Vale diction, Git commit formatting, and
    pull request descriptions.
*   **Project configuration** ([.tw-lint.yaml](../../.tw-lint.yaml)): Keep domain proper nouns (`vocab`), vendored
    upstream spec exclusions (`.agents/skills/mono-tui-design/references/**`), and verbatim quote prefixes centralized
    in `.tw-lint.yaml` rather than duplicating linter rules in prose.
*   **Verification commands**: Run `make docs-lint` (which executes `go run ./cmd/doom wads lint` and runs
    `tw-lint docs .` whenever `tw-lint` is available on `PATH` or via `TW_LINT`) and `make check` before finishing.
    Validate commit messages with `tw-lint commit` and pull requests with `tw-lint pr` when `tw-lint` is installed.

## Standalone baseline for contributors without the skill

External contributors and agents operating without the global `technical-writing` skill must preserve these core rules
enforced by `internal/repolint/lint_docs.go` and `.tw-lint.yaml`:

*   **One format per span and role discipline**: Never stack bold, italics, inline code, or links on the same span.
    Reserve backticks for literal code, commands, flags, paths, keys, and shortcuts; reserve `**...**` for UI labels
    and run-in list headings followed by a colon (`:`), never bolding first-column table cells in `README.md` or
    `CONTRIBUTING.md`; and reserve `*...*` for first-use terms and standalone game or megawad titles.
*   **Clean structure and 120-column wrapping**: Use sentence-case headings and table headers with no trailing
    punctuation, omit horizontal rules (`---`), wrap prose and code within 120 columns (excluding generated
    `README.md` preset tables and single-line `**Original**:` upstream quotes in [monospace-tui.md](monospace-tui.md)
    guarded by `<!-- markdownlint-disable-next-line MD013 -->`), and ensure all relative links, `#anchor` slugs, and
    fenced JSON blocks resolve and parse cleanly.
*   **Plain prose diction**: Omit decorative emojis, GitHub emoji shortcodes, ASCII arrows, italic parenthetical
    asides, optional plurals (`file(s)`), Latin abbreviations (`e.g.`, `i.e.`, `etc.`, `vs.`), and prose slashes (`/`),
    `&`, or `+` connectors.
*   **Code comments, commits, and pull requests**: Start exported Go doc comments with the symbol name, explain "why"
    in inline comments, prefix non-blocking review polish with `Nit:`, follow Chris Beams' imperative 50/72 commit
    rules, and complete [PULL_REQUEST_TEMPLATE.md](../../.github/PULL_REQUEST_TEMPLATE.md) in Google CL style (open
    `## Summary` with one or two concise sentences, put itemized gaps or changes into short unwrapped bullets rather
    than comma-chained paragraphs, and update the PR body via `gh pr edit` on follow-up commits).

## Repository surface boundaries and domain parity

*   **Player reference** (`README.md`): Reserve [README.md](../../README.md) strictly for players and end-users of the
    `doom` CLI. Enforce dual representation (both workflow prose and multi-column reference tables) for all public CLI
    commands, flags, `config.json` keys, environment variables, and TUI keybindings, document only code-verified
    behavior, and never expose hidden maintainer commands (`doom wads build`, `doom engines cfg sync`). Verified
    mechanically by `cmd/doom/doc_parity_test.go`, `internal/repolint`, and `internal/tui/theme_test.go`.
*   **Contributor guide**: Dedicate [CONTRIBUTING.md](../../CONTRIBUTING.md) to human open source contributors covering
    architecture, `Makefile` targets, Go style, developer recipes, testing conventions, and pull request checklists.
*   **Agent constitution and skills**: Keep [AGENTS.md](../../AGENTS.md) at the repository root (under 150 lines, with
    zero `.agents/AGENTS.md` copies or `CLAUDE.md` symlinks). Delegate domain rules to `.agents/rules/*.md` (under
    24,000 bytes each with valid YAML frontmatter) and contributor TUI workflows to `.agents/skills/*/SKILL.md`, while
    keeping the embedded player-facing skill isolated at [SKILL.md](../../skills/doom-cli/SKILL.md).
*   **Synchronized surfaces and validated snippets**: Whenever catalog presets, CLI commands, flags, config keys,
    themes, build targets, or core invariants change, update `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `.agents/`,
    `skills/doom-cli/SKILL.md`, and [llms.txt](../../llms.txt) in the same PR. Regenerate the `README.md` preset table
    via `go run ./cmd/doom wads build`; `"kind"` JSON examples must decode via `catalog.DecodeEntity`, and the
    `README.md` custom theme example must decode via `tui.CustomThemeFile`.
