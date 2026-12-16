# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.5.2] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.

## [0.5.1] - 2026-12-15

### Changed

- `go.mongodb.org/mongo-driver/v2` v2.10.0 → v2.11.0; indirect `golang.org/x/crypto` v0.61.0 (clears GO-2026-5932 from the module graph; not reachable before).

## [0.5.0] - 2026-12-14

### Changed (breaking)

- The exported field `Conn.DB` is removed; it was reset by `Close` while callers could read it without the lock. Use `Database()`.
- `Ping` on a nil or closed `Conn` returns `ErrClosed` (was `ErrInvalidConfig`).

### Added

- `New(ctx, cfg, opts ...Option)` and `WithClientOptions(...)`: adjust the driver options after `Config` is applied, for example to install a command monitor (logging, metrics, OpenTelemetry), without patching the library.
- `ErrClosed`.

### Security

- Errors from `New` no longer contain the password or the URI credentials (driver errors can quote the URI); the original error stays reachable with `errors.Is` / `errors.As`.
- `Config.String` / `%#v` / `slog` mask the password of a full URI even when it is not parseable (an unescaped `/` or `#`); before, such a URI was printed unchanged.
- `Close` is bounded (5s) when the context has no deadline, and wraps errors as `mongo close: ...`.

### Security

- `Validate` refuses credentials without TLS to a non-loopback host (a configured `Username`, or credentials in a full URI, with no `TLSEnable`, no `mongodb+srv://` and no `tls=true`). `AllowInsecure` accepts it on a trusted network. Before, the user name and all data crossed the network in clear text without any warning. **Behaviour change.**
- `Config.LogValue` (`slog.LogValuer`): the JSON handler no longer prints the password, URI credentials or `TLSKey`; before, only `fmt` verbs were masked.
- `TLSCert` without `TLSKey` (or the reverse) is an error instead of being silently ignored, which turned mutual TLS into one-way TLS.

### Changed

- `TLSEnable` no longer requires `TLSCA`: without it the server certificate is verified against the system roots, which is what Atlas and other managed clusters need. **Behaviour change** (a config that failed `Validate` now passes).
- `MinPoolSize` larger than `MaxPoolSize` fails `Validate` instead of at connect time.

### Internal

- `config_redact.go` merged into `config.go`.

## [0.4.2] - 2026-12-13

### Added

- Fuzz test for URI password redaction (`FuzzRedactedURI`).

## [0.4.1] - 2026-12-12

## [0.4.0] - 2026-12-12

### Security

- `Config` implements `String` / `GoString`; `Password`, `TLSKey` and credentials embedded in `Address` / `Addresses` URIs are masked.

### Removed

- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md` and the nested `examples/` modules (they used `replace => ../..` and a placeholder `v0.0.0`); the scenarios now live in compile-checked `Example*` functions.

### Changed

- `go` directive raised to 1.27.5.
- Tests renamed from opaque ids (`s056_*`, `s057_*`, `p1_`) to descriptive names; added `ExampleNew_replicaSet`.

### Changed

- The `go` directive is now 1.27.5 (fixes GO-2026-7038 and GO-2026-7052 in the standard library).

## [0.3.0] - 2026-12-11

### Security

- S-057: `WriteConcernConfig.WTimeout` is no longer dropped: when `SocketTimeout` is zero it becomes the client-side
  per-operation timeout (an explicit `SocketTimeout` wins). `Validate` and `ConfigDefault` now default
  `SocketTimeout` to 30s instead of leaving operations without a deadline (**behavior change**).

- S-056: `Validate` fails with `ErrInvalidConfig` when `Address` is a full `mongodb://` / `mongodb+srv://` URI and any
  of `Username`, `Password`, `AuthSource` or `Addresses` is also set (the URI used to win silently)
  (**behavior change**). Pick one form.
- S-056: an empty `Address` and empty `Addresses` is now rejected; `BuildURI` no longer falls back to
  `127.0.0.1:27017` (**behavior change**).
- S-056: a full URI with `tlsInsecure=true` or `tlsAllowInvalidCertificates=true` is rejected unless
  `Config.TLSInsecureSkipVerify` is also true (**behavior change**).

## [0.2.2] - 2026-11-30

### Breaking

- Migrated to `go.mongodb.org/mongo-driver/v2`. `Client.Database()`, `Conn.RawClient()` and `Conn.DB` now expose v2 `*mongo.Database` / `*mongo.Client`; update your imports to `go.mongodb.org/mongo-driver/v2/...` (including `bson`).
- `Config.SocketTimeout` now maps to the driver's `ClientOptions.Timeout` (v2 removed `SocketTimeout`).
- `WriteConcernConfig.WTimeout` is still validated but has no effect (v2 removed `wtimeout`).

### Unchanged

- `New(ctx, cfg)`, `Close`, `Ping`, `BuildURI`, `RedactedURI`, `Config`/`ConfigDefault` keep their signatures.

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

### Changed

- **Breaking:** removed deprecated `Conn.Client()`; use `RawClient()`.
- `Config.Validate` now validates `WriteConcern` (W, WTimeout, W=0 with J).
- Failed ping cleanup disconnects with a bounded timeout context.
- **Breaking:** `New` takes a `context.Context` first (combined with `ConnectTimeout`); `Conn` is safe for concurrent `Close`.

### Added

- `RedactedURI(cfg)` / `Config.RedactedURI()` for log-safe connection URIs.

## [0.1.0] - 2026-11-07

### Added

- Config-driven Mongo client with replica set, SRV, and TLS options.
