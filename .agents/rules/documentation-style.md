---
trigger: glob
description: "Repository documentation contracts, technical-writing skill integration, and parity verification."
globs: "**/*.md, llms.txt, .github/**/*, .tw-lint.yaml"
---

# Documentation contracts and technical writing synergy

Follow these contracts when editing player and contributor Markdown (`README.md`, `docs/*.md`, `CONTRIBUTING.md`,
`SECURITY.md`) as well as agent files (`AGENTS.md`, `.agents/**/*.md`, `skills/**/*.md`). Apply them equally to
`llms.txt`, `.github/**/*` templates and workflows, Go comments, commit messages, and pull request descriptions.

## Technical writing skill and deterministic linting

*   **Delegate general writing rules**: Use the `technical-writing` skill from
    [lock14/agent-skills](https://github.com/lock14/agent-skills) as the primary authority whenever available. It
    governs Diátaxis splits, dual representation, atomic bullets, non-accretion edits, and typography. It also enforces
    Vale diction, 80-column code comment wrapping, Git commit formatting, and pull request descriptions.
*   **Project configuration** ([.tw-lint.yaml](../../.tw-lint.yaml)): Keep domain proper nouns (`vocab`), vendored
    upstream spec exclusions (`.agents/skills/mono-tui-design/references/**`), and verbatim quote prefixes centralized
    in `.tw-lint.yaml` rather than duplicating linter rules in prose.
*   **Verification commands**: Run `make docs-lint` and `make check` before finishing. `make docs-lint` executes
    `go run ./cmd/doom-dev lint .` and runs `tw-lint docs .` when `tw-lint` is available on `PATH` or via `TW_LINT`.
    Validate commit messages with `tw-lint commit` and pull requests with `tw-lint pr` when `tw-lint` is available.

## Standalone baseline for contributors without the skill

External contributors and agents operating without the global `technical-writing` skill must preserve these core rules
enforced by `internal/repolint/lint_docs.go` and `.tw-lint.yaml`:

*   **One format per span and role discipline**: Never stack bold, italics, inline code, or links on the same span.
    Reserve backticks for literal code, commands, flags, paths, keys, and shortcuts. Reserve `**...**` for UI labels
    and run-in list headings followed by a colon (`:`), never bolding first-column table cells in user or contributor
    docs. Reserve `*...*` for first-use terms and standalone game or megawad titles.
*   **Clean structure, atomic bullets, and 120-column wrapping**:
    *   Use sentence-case headings and table headers with no trailing punctuation, and omit horizontal rules (`---`).
    *   Keep every leaf bullet focused on one discrete item or rule (`tw-atomic-bullets`), using a `- **Group**:` stem
        with indented sub-bullets when grouping multiple items.
    *   Wrap tracked Markdown prose and fenced code within 120 columns, excluding generated preset tables and
        single-line `**Original**:` upstream quotes in [monospace-tui.md](monospace-tui.md) guarded by
        `<!-- markdownlint-disable-next-line MD013 -->`.
    *   Ensure every relative link, `#anchor` slug, and fenced JSON block resolves and parses cleanly.
*   **Plain prose diction**: Omit decorative emojis, GitHub emoji shortcodes, ASCII arrows, and italic parenthetical
    asides. Replace optional plurals (`file(s)`) and Latin abbreviations (`e.g.`, `i.e.`, `etc.`, `vs.`) with plain
    English. Write "or" and "and" instead of prose slashes (`/`), `&`, or `+` connectors.
*   **Code comments, commits, and pull requests**:
    *   Start exported Go doc comments with the symbol name in complete sentences, explain "why" in inline comments, and
        wrap Go doc and implementation comments at 80 columns (`go doc` and diff width).
    *   Prefix non-blocking review polish with `Nit:` and follow Chris Beams' imperative 50/72 commit rules.
    *   Complete [PULL_REQUEST_TEMPLATE.md](../../.github/PULL_REQUEST_TEMPLATE.md) in Google CL style: open
        `## Summary` with one or two concise sentences, place itemized changes in atomic unwrapped bullets, and update
        the PR body via `gh pr edit` on follow-up commits.

## Repository surface boundaries and domain parity

*   **Progressive Diátaxis user docs** (`README.md` and `docs/`): Keep all player documentation free of hidden
    maintainer commands (`doom-dev`, `doom wads build`, `doom engines cfg sync`), repository directory trees, and contributor
    mechanics:
    *   [README.md](../../README.md): Concise player landing page and quick-start on-ramp (`<= 300` lines and `<= 25`
        rows per table via `tw-readme-onramp`).
    *   [docs/launcher-guide.md](../../docs/launcher-guide.md) and
        [docs/customization.md](../../docs/customization.md): Plain-English How-to guides holding conceptual prose for
        CLI flags, `config.json` keys, TUI workflows, themes, custom entities, and port profiles.
    *   [docs/reference.md](../../docs/reference.md): Unified searchable lookup sheet holding all multi-column user
        reference tables and the generated curated preset catalog.
    *   `cmd/doom/doc_parity_test.go`, `internal/repolint`, and `internal/tui/theme_test.go` verify dual representation
        and schema validity mechanically.
*   **Contributor guide**: Dedicate [CONTRIBUTING.md](../../CONTRIBUTING.md) to human open source contributors covering
    architecture, `Makefile` targets, Go style, developer recipes, testing conventions, and pull request checklists.
*   **Agent constitution and skills**: Keep [AGENTS.md](../../AGENTS.md) at the repository root (under 150 lines, with
    zero `.agents/AGENTS.md` copies or `CLAUDE.md` symlinks). Delegate domain rules to `.agents/rules/*.md` (under
    24,000 bytes each with valid YAML frontmatter) and contributor TUI workflows to `.agents/skills/*/SKILL.md`. Keep
    the embedded player-facing skill isolated at [SKILL.md](../../skills/doom-cli/SKILL.md).
*   **Synchronized surfaces and validated snippets**: Update all coupled docs in the same PR whenever presets, CLI
    commands, flags, settings, themes, or build targets change. Keep user docs (`README.md`, `docs/`,
    `skills/doom-cli/SKILL.md`) aligned with contributor and index files (`CONTRIBUTING.md`, `AGENTS.md`, `.agents/`,
    and [llms.txt](../../llms.txt)). Regenerate the `docs/reference.md` preset table via `go run ./cmd/doom-dev build .`.
    All `"kind"` JSON examples must decode via `catalog.DecodeEntity`, and the `docs/customization.md` custom theme
    example must decode via `tui.CustomThemeFile`.
