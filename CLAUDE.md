# go-i18n AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-i18n`: a JSON message-bundle loading engine built on nicksnyder/go-i18n.
- Depends on no other go-*. Consumers: go-app-kit (errcode messages) and the demo APIs (`i18n.dir`, with the `Language` header falling back to `default_lang`).
- `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API overview (see doc.go / README for detail)

| Entry point | Notes |
|---|---|
| `NewEngine(cfg Config) (*Engine, error)` | Loads the JSON messages under `i18n.dir`; the caller injects Config |
| `engine.go` | Translation lookup (locale then fallback) |

- Subpackage `locale`: the context language tag and Accept-Language parsing (formerly `go-app-kit/locale`; standard library only).

## Design constraints (doc.go is the source of truth)

- The caller injects `Config` (`dir`, `default_lang`). No viper, no environment reads, no `Fatal`, no package-level singletons.
- Message files are the caller's to maintain. The library does no hot reloading: watching belongs to go-nacos, which keeps the two concerns separate.

## Rules for changing this library

- A change to the public API or to the fallback lookup semantics goes in the CHANGELOG, then ask the maintainer to tag; a breaking one takes a major version.
- Do not touch the application side's `go.mod` and do not add a `replace`.
- Tests: write JSON fixtures into a temporary directory, covering a missing key, language fallback, and a malformed file.
- The README has exactly four sections (Install / Quick start / Examples / License). The Quick start shows how an application actually calls the library and must contain no test scaffolding (no `httptest`, no fake server, no recorder); `example_test.go` carries the compiled proof, and the two no longer have to match word for word. Every exported identifier carries English godoc.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)
