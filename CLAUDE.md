# go-mongo AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-mongo`: a thin wrapper over the official mongo-driver.
- Depends on no other go-*. Consumers: the demo APIs treat it as an optional dependency — when mongodb is not configured the client is nil.
- `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API overview (see doc.go / README for detail)

| Entry point | Notes |
|---|---|
| `New(ctx, cfg Config) (Client, error)` | Standalone, replica set or `mongodb+srv`; the connection-pool parameters live in Config |
| The `Client` interface (`client_iface.go`) | Makes mocking easy |
| `uri.go` / `options.go` | URI assembly and read preference |

Convention: call `New` once, share it across the process, and `Close` on exit.

## Design constraints (doc.go is the source of truth)

- The caller injects `Config`. No viper, no environment reads, no `log.Fatal`, no package-level singletons.
- Secure defaults: connecting to a non-loopback host with credentials requires TLS. `TLSEnable` without a CA uses the system roots, and `mongodb+srv` enables TLS by default; anything else needs `AllowInsecure`. The connection string's password never reaches a log or an error, because `String`, `GoString`, `LogValue` and `RedactedURI` redact it.

## Rules for changing this library

- A breaking change to the public API, in particular the `Client` interface's method set, takes CHANGELOG plus a major version. A behaviour change goes in the CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- Tests: construction success and failure, URI edges (srv, replica set, read preference), and an idempotent Close. `v2_test.go` covers driver v2 behaviour.
- The README has exactly four sections (Install / Quick start / Examples / License). The Quick start shows how an application actually calls the library and must contain no test scaffolding (no `httptest`, no fake server, no recorder); `example_test.go` carries the compiled proof, and the two no longer have to match word for word. Every exported identifier carries English godoc.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)
