## Named-value assignments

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
- `docs.pointer_file` = `AGENTS.md`

## Pre-Step-1

`docs/images/` and `docs/videos/` hold rendered media and tape sources, not prose surfaces: point at them, never document their contents.

## Pre-Step-3

Do not describe package import boundaries or list a package's importers; the depguard rules in `.golangci.yml` own them.
