---
name: go-i18n-dev
description: >-
  Modify, extend, or fix the go-i18n library (JSON bundle loader with locale
  fallback). Use when the user asks to change go-i18n itself or a defect is
  found. Not for adding app translation files or errcode message work.
---

# Working on the go-i18n library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- The fallback lookup order (locale, then `default_lang`, then the key verbatim) is a contract that go-app-kit's errcode depends on. Changing it is breaking: CHANGELOG plus a major version.
- No hot reloading and no file watching here; that belongs to go-nacos. No viper, no environment reads, no Fatal, no singletons.
- Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read [doc.go](../../../doc.go) and `go doc .`.
2. Implement, with tests using fixtures in a temporary directory: a missing key, fallback, and malformed JSON.
3. Keep `doc.go`, `example_test.go` and `CHANGELOG.md` in step.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag.

## Done checklist

- [ ] A change to the fallback semantics is flagged and its effect on the kit assessed
- [ ] CHANGELOG and examples are in step, and a tag has been requested
