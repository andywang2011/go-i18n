# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.2] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- The stale `0.2.1` entry no longer sits above `[Unreleased]`; it is back in release order and the Keep a Changelog preamble it had split is whole again.

## [0.4.1] - 2026-12-15

### Changed

- `golang.org/x/text` v0.43.0 → v0.45.0.

## [0.4.0] - 2026-12-14

### Changed (breaking)

- The exported field `Engine.Bundle` is removed; `Reload` replaced it under a lock readers of the field did not take. Use `CurrentBundle()` (or `NewLocalizer`).

### Security

- Message files must be regular files (a symlink could point outside `Dir`, a FIFO would block the load) and at most 8 MiB.
- `NewLocalizer` cuts its language argument to 1 KiB before parsing.
- `Reload(nil)` no longer panics.

### Security

- `locale.ParseAcceptLanguage` parses at most the first 1024 bytes of the header. Servers accept headers up to 1 MiB, which would be split and sorted on every request.

### Fixed

- `ParseAcceptLanguage` accepts `zh_CN` style tags (underscore) as sent by some clients.
- `Config.Validate` errors name the directory and the problem (`dir "x": no such file`, `dir is required`) and still match `os.ErrInvalid` / `os.ErrNotExist` with `errors.Is`.

### Added

- `Engine.CurrentBundle()`: reads the bundle under the lock that `Reload` takes. The exported `Bundle` field cannot be, and its doc now says so.

## [0.3.1] - 2026-12-12

## [0.3.0] - 2026-12-12

### Added

- `locale` subpackage (moved from `go-app-kit/locale`, import path `github.com/andywang2011/go-i18n/locale`): language tag on `context.Context` and `Accept-Language` parsing. It has no dependencies beyond the standard library.

### Removed

- The nested `examples` module, `CODE_OF_CONDUCT.md` and `CONTRIBUTING.md`.

### Changed

- The `go` directive is now 1.27.5 (fixes GO-2026-7038 and GO-2026-7052 in the standard library).

## [0.2.3] - 2026-12-11

### Fixed

- `.yaml` / `.yml` message files are loaded, as `Config.Dir` documents (I18-002).

### Security

- Minimum Go version is now 1.27.4 (GO-2026-6859, `net/http` `MaxBytesReader` crash).

## [0.2.2] - 2026-11-30


### Added

- `Engine.Reload(ctx)` re-walks the configured JSON directory and replaces the in-memory bundle (RWMutex).

## [0.2.1] - 2026-11-29

### Added

- AI agent scaffolding (CLAUDE.md, AGENTS.md, .claude skill, .agents, .cursor rule).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).



- An invalid `Config.DefaultLang` now returns an error from `Config.Validate` / `NewEngine` instead of silently falling back to English.

## [0.1.0] - 2026-11-07

### Added

- Engine that walks a directory of JSON bundles and returns per-request localizers.
