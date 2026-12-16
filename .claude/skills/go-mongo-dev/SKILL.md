---
name: go-mongo-dev
description: >-
  Modify, extend, or fix the go-mongo library (mongo-driver wrapper: URI, pool,
  read preference, TLS). Use when the user asks to change go-mongo itself or a
  defect is found while using it. Not for writing demo repository code.
---

# Working on the go-mongo library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- A change to the `Client` interface's method set is breaking: CHANGELOG plus a major version.
- No viper, no environment reads, no Fatal, no singletons. TLS first. The connection string's password never reaches a log or an error.
- Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read [doc.go](../../../doc.go) and `go doc .`.
2. Implement, with tests: construction success and failure, URI edges (srv, replica set, read preference), and an idempotent Close.
3. Keep `doc.go`, `example_test.go` and `CHANGELOG.md` in step.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag.

## Done checklist

- [ ] The interface and the URI-assembly behaviour are covered by tests
- [ ] No sensitive value reaches a log
- [ ] CHANGELOG and examples are in step, and a tag has been requested
