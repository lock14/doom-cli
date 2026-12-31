---
trigger: glob
description: "Repository documentation contracts, technical-writing skill integration, and parity verification."
globs: "**/*.md, llms.txt, .github/**/*, .tw-lint.yaml"
---

# Documentation contracts and technical writing synergy

Follow these contracts when editing player and contributor Markdown, agent docs (`AGENTS.md`, `.agents/`, `skills/`),
`llms.txt`, and `.github/` templates. Apply them equally to Go comments, commit messages, and pull request descriptions.

## Technical writing skill and deterministic linting

*   **Delegate general writing rules**: Use the `technical-writing` skill from
    [lock14/agent-skills](https://github.com/lock14/agent-skills) as the primary authority whenever available.
    *   Governs Diátaxis splits, progressive disclosure, dual representation, atomic bullets, scannable prose,
        non-accretion edits, and typography.
    *   Enforces Vale diction, VCS commit formatting, pull request descriptions, and native language doc-comment
        precedence.
*   **Project configuration** ([.tw-lint.yaml](../../.tw-lint.yaml)): Keep domain proper nouns (`vocab`), vendored
    upstream spec exclusions (`.agents/skills/mono-tui-design/references/**`), and verbatim quote prefixes centralized
    in `.tw-lint.yaml` rather than duplicating linter rules in prose.
*   **Verification commands**:
    *   Run `make docs-lint` and `make check` before finishing.
    *   `make docs-lint` runs `go run ./cmd/doom-dev lint .` and invokes `tw-lint docs .` when available on `PATH` or
        via `TW_LINT`.
    *   Validate VCS commit messages with `tw-lint commit` and pull requests with `tw-lint pr` when `tw-lint` is
        available.

## Standalone baseline for contributors without the skill

External contributors and agents operating without the global `technical-writing` skill must preserve these core rules
enforced by `internal/repolint/lint_docs.go` and `.tw-lint.yaml`:

*   **One format per span and role discipline**:
    *   Never stack bold, italics, inline code, or links on the same span.
    *   Reserve backticks for literal code, commands, flags, paths, keys, and shortcuts.
    *   Reserve `**...**` for UI labels and run-in list headings followed by a colon (`:`). Never bold first-column table
        cells in user or contributor docs.
    *   Reserve `*...*` for first-use terms and standalone game or megawad titles.
*   **Clean structure, progressive disclosure, and 120-column wrapping**:
    *   Use sentence-case headings and table headers with no trailing punctuation, and omit horizontal rules (`---`).
    *   Layer information across files and sections so readers see the common case first and pull deeper mechanics on
        demand.
    *   Keep leaf bullets focused on one topic (`tw-atomic-bullets`): 55 words, 2 sentences, and 8 inline code spans max.
        Use a `- **Group**:` stem with indented sub-bullets for multi-item rules.
    *   Keep prose scannable (`tw-scannable-prose`): cap sentences at 6 inline code spans and parentheticals at 10 words
        overall, or 5 words mid-clause. Show short code snippets instead of narrating multi-symbol APIs.
    *   Wrap tracked Markdown prose and fenced code within 120 columns, excluding generated preset tables and
        single-line `**Original**:` upstream quotes in [monospace-tui.md](monospace-tui.md) guarded by
        `<!-- markdownlint-disable-next-line MD013 -->`.
    *   Ensure every relative link, `#anchor` slug, and fenced JSON block resolves and parses cleanly.
*   **Plain prose diction**:
    *   Omit decorative emojis, GitHub emoji shortcodes, ASCII arrows, and italic parenthetical asides.
    *   Replace optional plurals (`file(s)`) and Latin abbreviations with plain English.
    *   Write "or" and "and" instead of prose slashes (`/`), `&`, or `+` connectors.
*   **Native Go doc comments, VCS commits, and pull requests**:
    *   Follow native `go doc` conventions inside source files: start exported doc comments with the symbol name in
        complete sentences, explain "why" in inline comments, and wrap Go comments at 80 columns.
    *   Prefix non-blocking review polish with `Nit:` and follow Chris Beams' imperative 50/72 VCS commit rules.
    *   Complete [PULL_REQUEST_TEMPLATE.md](../../.github/PULL_REQUEST_TEMPLATE.md) in Google CL style: open
        `## Summary` with one or two concise sentences and list changes in unwrapped atomic bullets.
    *   Update the PR body via `gh pr edit` on follow-up commits.

## Repository surface boundaries and domain parity

*   **Progressive Diátaxis user docs** (`README.md` and `docs/`):
    *   Keep all player documentation free of hidden maintainer commands, repository directory trees, and contributor
        mechanics.
    *   [README.md](../../README.md): Concise player landing page and quick-start on-ramp (`<= 300` lines and `<= 25`
        rows per table via `tw-readme-onramp`).
    *   [docs/launcher-guide.md](../../docs/launcher-guide.md) and
        [docs/customization.md](../../docs/customization.md): Plain-English How-to guides covering workflows, flags,
        settings, themes, custom entities, and port profiles.
    *   [docs/reference.md](../../docs/reference.md): Unified searchable lookup sheet holding all multi-column user
        reference tables and the generated curated preset catalog.
    *   `cmd/doom/doc_parity_test.go`, `internal/repolint`, and `internal/tui/theme_test.go` verify dual representation
        and schema validity mechanically.
*   **Contributor guide**: Dedicate [CONTRIBUTING.md](../../CONTRIBUTING.md) to human open source contributors covering
    architecture, `Makefile` targets, Go style, developer recipes, testing conventions, and pull request checklists.
*   **Agent constitution and skills**:
    *   Keep [AGENTS.md](../../AGENTS.md) at the repository root under 150 lines, with zero `.agents/AGENTS.md` copies
        or `CLAUDE.md` symlinks.
    *   Delegate domain rules to `.agents/rules/*.md`, each under 24,000 bytes with valid YAML frontmatter. Put
        contributor TUI workflows in `.agents/skills/*/SKILL.md`.
    *   Keep the embedded player-facing skill isolated at [SKILL.md](../../skills/doom-cli/SKILL.md).
*   **Synchronized surfaces and validated snippets**:
    *   Update all coupled docs in the same PR whenever presets, CLI commands, flags, settings, themes, or build targets
        change.
    *   Keep user docs aligned with contributor and index files (`CONTRIBUTING.md`, `AGENTS.md`, `.agents/`, and
        [llms.txt](../../llms.txt)).
    *   Regenerate the `docs/reference.md` preset table via `go run ./cmd/doom-dev build .`.
    *   Validate all `"kind"` JSON examples via `catalog.DecodeEntity` and the custom theme example in
        `docs/customization.md` via `tui.CustomThemeFile`.
