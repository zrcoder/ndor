# Contributing to Ndor

Bug fixes, tutorials, examples, translations and new modules are welcome, under the
[MIT License](LICENSE).

## Setup

Go 1.27.5+ and [Task](https://taskfile.dev). Every command is defined in
[Taskfile.yml](Taskfile.yml).

```bash
git clone https://github.com/zrcoder/ndor.git && cd ndor
task dev    # run the app
task test   # go test ./...
```

## Layout

- `internal/app/{ndor,turtle,flow}` — UI; `internal/core/*` — logic; `internal/core/api/*` — XGo API.
- `cmd/ndor/` — GUI entry (`mygo.json` main); `gox.mod`, `classfile.go` — XGo classfile framework; `examples/` — runnable XGo demos.
- `ndor/`, `flow/` — public Go APIs; `internal/app/assets` — wiki, icons, practice levels.
- `internal/app/locales` — i18n catalog; `scripts/` — dev tools.
- `images/` — app icon (`icon.png`) and README screenshots.

## Rules

- **Comments** — one short English line, only for constraints the code cannot show.
- **Function order** — `task fix` reorders top-level functions automatically.
- **Type order** — a type declaration comes before its constructor and its methods.
- **Files** — `a.go` → `a_test.go`; merge files too small to stand alone, and their tests too.
- **Generated files** — never hand-edit `internal/core/exported/*`,
  `internal/core/prelude/*_gen.go`, `internal/app/locales/catalog_gen.go`; run `task gen`.
- **User-facing text** — visible strings live in `internal/app/locales`; only labels meant
  for assistive technology may stay English.
- **Docs and tutorials** — code samples are always English, even on Chinese pages; real
  user text stays quoted.
- **XGo API** — `internal/core/api/*/classfile.go` is host wiring only; user-facing methods
  and constants belong in the sibling `<module>.go`, and must also appear as prelude
  variables and in the editor completions.

## Commits

Split by topic; each commit builds and passes tests on its own. No `Co-authored-by`
trailers — describe user-visible changes in the pull request body.

Before a pull request: `task gen vet fix test` (they run in that order).

## Issues

Include the app version, OS, module and a minimal reproducing sample.
