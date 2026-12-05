# Changelog

## v0.15.1 - 2026-12-04

- Security: upgrade `go-jose` from v3.0.5 to v4.1.9, fixing three DoS
  advisories: crafted RSA JWKs consuming excess CPU, deeply nested JSON causing
  a stack overflow, and panics during CBC-HMAC decryption. The v3 line has no
  patched release.
- Security: confine LFS storage paths with `os.Root` and `filepath.IsLocal`.
  This closes the CodeQL path-injection alerts and also blocks symlink escapes
  outside the per-repository LFS root.
- Security: build with Go 1.27.4 in CI and container images for the `net/http`
  standard-library fix. The Guix package remains on Go 1.27.3 until the Guix
  channel updates.
- Clarify that access-token hashing uses SHA-256 as a deterministic lookup
  digest for 160-bit random tokens, not as a password hash; passwords remain
  bcrypt. The CodeQL weak-hashing alert is a false positive.

## v0.15.0 - 2026-12-03

- Track `last_used_at` for access tokens and show it in `token list`.
- Add `token revoke-all --yes` to revoke every token for the current user.
- Add an in-tree Guix package and a Nix package/flake, expand the Guix
  `manifest.scm`, and add `make fix-diff` for reviewing modernizations.

## v0.14.2 - 2026-12-02

- Refresh Go dependencies through Dependabot: `bubbletea` v2.2.0, `bubbles`
  v2.2.2, `lipgloss` v2.1.1, `wish` v2.0.6, `bubblezone` v2.0.1,
  `modernc.org/sqlite` v1.63.0, `golang.org/x/crypto` v0.59.0,
  `golang.org/x/sync` v0.25.0, and related transitive modules.

## v0.14.1 - 2026-10-26

- Fix container publishing so GHCR advertises only the real `linux/amd64` and
  `linux/arm64` images. The provenance attestation is no longer published as an
  extra `unknown/unknown` platform.
- Build and publish images only for version tags or manual dispatch, and make
  the `latest` tag follow the newest release instead of branch builds.
- Add `SECURITY.md` with supported versions and private vulnerability reporting.
- Trim CI: remove the container smoke build, drop the no-op sync workflows, and
  add concurrency cancellation, timeouts, and path filters.
- Add `.dockerignore` to keep container build contexts small.

## v0.14.0 - 2026-10-26

- Sync with the final upstream Soft Serve `v0.12.4` feature set: anonymous and
  keyless access overrides, default repository creation, `repo mirror`,
  multi-location README discovery, hardened import/mirror validation, and the
  upstream security fixes.
- Keep the fork's hardening and operations layer on top: strict mode, hardened
  SSH algorithms and rate limiting, `GIT_CONE_*` precedence, Gotify alerts,
  `audit`, `doctor`, and `repo verify`.
- Move to Go 1.27.3, apply `go fix` modernizers, and refresh dependencies.
- Use Zig's C compiler (`CC="zig cc"`) for cgo-based tooling in the Guix
  environment.
- Remove the retired Codeberg pipe configuration and the upstream Taskfile in
  favor of the fork's GitHub Actions and Makefile.

## v0.13.3 - 2026-05-01

- Fix `ssh audit` so negotiated `hostkey`, `cipher`, `kex`, and `kex-pq` are
  reported correctly from wrapped `*ssh.ServerConn` session metadata.
- Reject unknown SSH public keys during authentication; only registered user
  keys or configured bootstrap admin keys may complete public-key auth.
- Add defense-in-depth validation in the SSH authentication middleware so
  unknown public keys are denied even if the initial auth gate is bypassed.
- Fix test infrastructure panic in `pkg/test.RandomPort()` when local listeners
  are unavailable.
- Make SSH session tests independent from env var overrides and skip
  listener-dependent cases cleanly in restricted environments.
