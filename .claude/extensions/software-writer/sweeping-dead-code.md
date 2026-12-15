## Named-value assignments

- `project.stacks` = `go` (single stack; `go.mod`, Go 1.26)
- `sweep.exclude` = `.reference` (pinned upstream Codex submodule, read-only)
- `sweep.tools` =
  - Go, deadcode, one command per GOOS and tag set:
    - `GOOS=darwin deadcode -json ./cmd/cc-port`
    - `GOOS=linux deadcode -json ./cmd/cc-port`
    - `GOOS=darwin deadcode -json -tags logo ./cmd/cc-port`
    - `GOOS=linux deadcode -json -tags logo ./cmd/cc-port`
    - `GOOS=darwin deadcode -json -filter '/docs/videos/fixtures' ./docs/videos/fixtures/cmd/seed-home`
    - `GOOS=linux deadcode -json -filter '/docs/videos/fixtures' ./docs/videos/fixtures/cmd/seed-home`
  - Go, golangci-lint `unused` (replaces the standalone staticcheck row; the project runs staticcheck and `unused` through golangci-lint), once per `logo` tag state:
    - `golangci-lint run --enable-only unused --build-tags integration,large,logo --output.json.path=stdout ./...`
    - `golangci-lint run --enable-only unused --build-tags integration,large --output.json.path=stdout ./...`

## Post-Step-3

Mark a definition `test` side when it lives in `export_test.go` or in `internal/tool/claude/claudetest`, `internal/tool/codex/codextest`, `internal/progress/progresstest` or `internal/testmain`; record the `test-only-packages` depguard rule in `.golangci.yml` as the side evidence.

## Pre-Step-4

Run each deadcode command with the pinned binary `DEVELOPMENT.md` §Tests and lint names, in place of a bare `deadcode`. When that binary is missing, skip the deadcode commands and report them as not run. A `deadcode` from `go run` cannot run a non-host `GOOS` pass.

## Pre-Step-5

`version` in `cmd/cc-port/main.go` is assigned by the linker (`-X main.version` in `.goreleaser.yml`), so a name search finds no writer for it. Treat it as written.
