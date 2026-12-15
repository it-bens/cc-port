## Named-value assignments

- `project.stacks` = `go` (single stack; `go.mod`, Go 1.26)
- `code.primitives` =
  | Call shape | Reach for | In-repo helper | Invariant carried |
  |---|---|---|---|
  | Substring rewrite of a path-shaped string | `strings.ReplaceAll`, `strings.Replace`, `bytes.ReplaceAll` | `rewrite.ReplacePathInBytes` (JSON-emitter bytes: `rewrite.ReplacePathInBytesWithJSONEscape`) | Boundary-aware match; read `docs/design-rules.md` §Substitute one project path for another in user-owned data and `internal/rewrite/README.md` §Boundary rules. |
  | Count or probe path references in bytes | `strings.Count`, `strings.Contains`, `bytes.Contains` | `rewrite.CountPathInBytes` / `rewrite.CountPathInBytesWithJSONEscape`; presence only: `rewrite.ContainsBoundedPath` | Dry-run counts match apply; read `docs/design-rules.md` §Substitute one project path for another in user-owned data and `internal/rewrite/README.md` §Boundary rules. |
  | Test whether one path sits under another, or splice a new prefix onto one value | `strings.HasPrefix(candidate, parent+"/")` | `rewrite.IsBoundaryDescendant`, `rewrite.ReplaceBoundedPrefix` | Same boundary rule as row 1. |
  | Edit a key in `~/.claude.json` or another user-owned JSON file | `json.Marshal`/`json.Unmarshal` round-trip | `gjson` reads, `sjson` writes | The file's formatting is data; build project-key paths through `gjson.Escape`; read `internal/tool/claude/README.md` §Stage and Finalize (import). |
  | Rewrite a project path in a user-owned TOML file | `toml` round-trip, `strings.ReplaceAll` | `rewrite.TOMLPathRewrite` | Comments and order survive; read `internal/rewrite/README.md` §TOML boundary rules. |
  | Line-scan an untrusted JSONL stream or rules file | `bufio.NewScanner(r)` with the default buffer | The same scanner with an explicit `.Buffer` cap; `claude.MaxHistoryLine` (16 MiB) for `history.jsonl` | Explicit line cap; read `docs/design-rules.md` §Handle arbitrarily-sized user-supplied input. |
  | Read an archive entry into the local filesystem | `os.OpenFile(filepath.Join(base, entry))` with hand-rolled containment | `archive.OpenReader`, `archive.StageSibling`, caps via `archive.Caps` (`archive.DefaultCaps`) | Containment and decompression caps; read `internal/archive/README.md` §Entry decompression caps and §os.Root containment. |
  | Rewrite a path stored in a SQLite column | Hand-written `UPDATE` with `replace()` or `LIKE`; byte-editing the `.sqlite` file | `sqlrewrite.Open`, then `DB.Begin` and `DB.RewriteTextColumn` / `DB.UpdateColumnsByKey` / `DB.UpdateColumnsByRowID` with the `*Tx`; count with `sqlrewrite.CountTextColumnRO` | Boundary-aware, keyed, checkpointed writes; read `internal/sqlrewrite/README.md` §Contracts. |
  | Compute the on-disk encoded directory for a project path | `claude.EncodePath(path)` directly | `tool.ResolveProjectPath(path)` first, then `claude.EncodePath` | Resolve symlinks before encoding; read `internal/tool/claude/README.md` §Path encoding. |
  | Resolve a destination through symlinks before file operations | `filepath.EvalSymlinks` on the full path | `fsutil.ResolveExistingAncestor` (absolute input only; panics on a relative path) | Resolves the closest existing ancestor; read `internal/fsutil/README.md` §Absolute-path contract for ResolveExistingAncestor. |
  | Write one file atomically | `os.WriteFile`, `os.Create` plus write | `rewrite.SafeWriteFile` | Write-then-rename; read `internal/rewrite/README.md` §Public API. |
  | Promote several staged files or a staged directory with rollback | Sequential `os.Rename` | `rewrite.SafeRenamePromoter` (`StageFile`, `Promote`, `Rollback`); `rewrite.PromoteDir` for a directory | Rolls back already-promoted files on failure and joins a rollback error into the return; read `internal/rewrite/README.md` §Public API and §Directory promotion. |
  | Hold the apply lock for a mutating command | `flock` directly, an ad-hoc lockfile | `lock.WithLock`, or `lock.Acquire` with `lock.WitnessFor` and `lock.RecheckActiveWriters` | Witness before flock; read `internal/lock/README.md` §Concurrency guard. |
  | Copy a directory tree | `filepath.Walk` plus `os.ReadFile` | `fsutil.CopyDir` | Symlinks replicated, never followed; read `internal/fsutil/README.md` §Symlink replication for CopyDir. |
- `code.di_pattern` = Read `docs/design-rules.md` §Plug an injectable dependency into a function. The composition root is `cmd/cc-port` (`newToolSet` in `cmd/cc-port/tools.go`); stream rules: `cmd/cc-port/README.md` §Stream routing.
- `code.export_conventions` = No Go package is a published API (`docs/architecture.md` §Layout). Before adding an export category or a session-keyed directory, read `docs/design-rules.md` §Add a category, session-keyed directory, or user-wide rewrite target.
- `code.dead_code_check` = `CI=1 make deadcode`. Fix a finding for a test-only helper as root `AGENTS.md` directs; never add a production call to keep it alive.
- `code.footgun_additions` =
  - A gjson/sjson path built from a user path or JSON key by concatenation: read `internal/tool/claude/README.md` §Stage and Finalize (import).
  - `io.ReadAll`, `bufio.Reader.ReadBytes` or `ReadString` on untrusted input with no byte cap: read `docs/design-rules.md` §Handle arbitrarily-sized user-supplied input.
  - `_ = x.Close()`, `_ = os.Remove(...)` or an ignored restore or rollback error on a path that wrote or staged data: read `docs/design-rules.md` §Propagate errors from unwind paths.
  - An `os.Stat`/`os.Lstat` error treated as "does not exist": read `docs/design-rules.md` §Propagate errors from unwind paths.
  - A file that may carry secrets (history, `~/.claude.json`, transcripts, archives) written with `0o644`: read `docs/design-rules.md` §Write a command body that mutates user state.
  - `claude.EncodePath` output decoded, normalized or assumed unique: read `internal/tool/claude/README.md` §Path encoding.
  - A package-level flag variable shared across command constructors, or a branch on a tool's name in a generic command package: read `cmd/cc-port/README.md` §Constructor isolation and `docs/architecture.md` §The tool contract.
- `code.comment_enforcement` = revive's `exported` rule (default rules enabled in `.golangci.yml`) requires a doc comment on every exported symbol; never delete one.
- `comments.preserve_patterns` =
  - `//go:build` constraint lines
  - `//nolint:<linter>` directives and their trailing reason (`nolintlint` requires both)
  - `#nosec` annotations
- `domain.terms` = `witness`, `active writer`, `surface`, `placeholder`, `adapter`, `workspace`, `opaque`, `encoded directory`, `session-keyed`
- `docs.surfaces` =
  | Surface | Owns | Shape | Single-owner |
  |---|---|---|---|
  | Root `README.md` | pitch, install, release verification, command tour, development pointer, license | one section per command | enforced |
  | `DEVELOPMENT.md` | dev setup, Codex reference submodule, Claude Code plugin notes, test and lint commands, demo-video rendering, commit conventions, release process | task-oriented sections | enforced |
  | `SECURITY.md` | supported versions and the vulnerability-reporting route | Supported versions / Reporting a vulnerability | enforced |
  | Module `README.md` (`internal/**/README.md`, `cmd/cc-port/README.md`) | the module's purpose, public API, contracts, quirks, tests | module-specific sections between Public API and Contracts are allowed (`cmd/cc-port`: Commands, Constructor pattern, Stream routing; `claudetest`: Fixture shape) | enforced |
  | `dev/s3/README.md` | the local S3 backend's lifecycle, endpoint and credentials, bootstrap and smoke test | Lifecycle / Endpoint and credentials / Auto-bootstrap / Smoke test | enforced |
  | `docs/architecture.md` | cross-module narrative, invariant-to-owner index, sections tagged `(cross-cutting)`, crash and idempotence contract | layout tree, tool-contract narrative | enforced |
  | `docs/design-rules.md` | task-keyed rules: the approach that holds in cc-port for a named task and the failure modes it avoids | one `##` per task; rule, `**Don't**`, `**See**` pointing at the owning module README | enforced |
  | `docs/claude-code-behavior.md` | Claude Code file-write behavior established by experiment: the version measured, each experiment's question, procedure, observations and result, the relevance to cc-port, open questions | Summary / Materials and methods / one section per experiment (Question, Procedure, Observations, Result) / Relevance to cc-port / Open questions / Reproducing; procedures and results only, no raw logs, machine paths, PIDs or timestamps | enforced |
  | Module `AGENTS.md` and root `AGENTS.md` | pointer map into the adjacent README (root: cross-module map) | built-in pointer skeleton | enforced |
  | `CLAUDE.md` companions | nothing: a one-line `@AGENTS.md` include; the root `CLAUDE.md` additionally carries the skill-invocation table | single line (root: line plus table) | exempt (structural include) |

## Pre-Step-3

Before writing code for a task `docs/design-rules.md` covers, read its matching section.

Before encoding an assumption about Codex behavior (rollout line shape, state-database schema or column meaning, memories baseline, path normalization), read `docs/architecture.md` §Codex upstream reference (cross-cutting) and consult `.reference/codex` as it directs.

Before encoding an assumption about how Claude Code writes files (locks, appends, atomicity), read `docs/claude-code-behavior.md` and use a measured result from it.

## Post-Step-5

After the last line of the change passes this step, run `CI=1 make lint`. On a depguard finding, follow the import-boundary rule in root `AGENTS.md`.
