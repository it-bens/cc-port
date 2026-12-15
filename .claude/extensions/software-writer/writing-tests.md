## Named-value assignments

- `project.stacks` = `go` (single stack; `go.mod`, Go 1.26)
- `tests.frameworks` = stdlib `testing` with testify (`github.com/stretchr/testify`); runner `go test`. Read `DEVELOPMENT.md` §Tests and lint for the build tags and the `make` runners. `require` for preconditions, `assert` for behavioral claims after the act. Test-only libraries: `go-cmp`, `teatest`, `charmbracelet/x/ansi`, `gocloud.dev/blob/memblob`, `internal/progress/progresstest`.
- `tests.skip_subjects` =
  - `internal/credentials/prompt.go`
  - `internal/tool/codex/codexschema/**`
- `tests.fixture_sources` = Before choosing a fixture source, read `internal/tool/claude/claudetest/README.md` §Public API, `internal/tool/codex/README.md` §Tests, `cmd/cc-port/README.md` §Tests (`writeFixtureArchive`) and, before writing a `TestMain`, `internal/testmain/README.md` §Public API. Extend these helpers before adding one.
- `tests.parallelism` = Call `t.Parallel()` only when the test calls no `t.Setenv` or `t.Chdir`, swaps no package-level variable, and writes only under its own `t.TempDir()`. Mutate bytes shared across parallel tests only on a `bytes.Clone` copy. Pass fixture homes by explicit flags. Read `internal/tool/claude/claudetest/README.md` §Public API (`RunWithIsolatedHome`) and `internal/tool/codex/README.md` §Tests for which tests run with an isolated HOME and which still read the host's `/etc/codex`.
- `tests.scale_gating` = Read `internal/importer/README.md` §Tests for the `//go:build large` tier and its small-cap variant, and `DEVELOPMENT.md` §Tests and lint for `make test-large`. State any branch only the large variant reaches in its leading comment.

## Post-Step-2

Read `internal/tool/claude/claudetest/README.md` §Public API and `internal/tool/codex/README.md` §Public API for the workspace and adapter constructors that take process seams, and `cmd/cc-port/README.md` §Tests for `newTestToolSet`. Capture command output through `cmd.SetOut`/`cmd.SetErr`.

## Post-Step-6

Run `CI=1 make lint`; `DEVELOPMENT.md` §Tests and lint lists its passes and build tags. Fix a deadcode finding for a test-only helper as root `AGENTS.md` directs.
