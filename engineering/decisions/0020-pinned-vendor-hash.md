# ADR-0020: Pin vendorHash again and stop committing vendor/

**Status**: accepted

**Date**: 2026-12-11

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T44. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

toolsmith supersedes T36: the flake pins `vendorHash` again and `vendor/` is no longer committed, chassis-wide including the skeleton (*pinned-vendor-hash*, implemented first in a private GitLab tool). The skeleton ships `contrib/update-vendor-hash`, from ky and the source tool: it writes a placeholder hash, builds `.#default.goModules`, reads the hash that nix reports, and writes it back, so nobody copies a hash by hand. It builds `.#default`, so the script carries no tool name and is byte-identical in every tool. `make deps` runs `go mod tidy`, then the script. A `vendor-hash` pre-commit hook runs the script only when a commit changes `go.mod` or `go.sum` (`files: '^go\.(mod|sum)$'`, `pass_filenames: false`). Like the other fixers, it writes `flake.nix` and stops the commit; `SKIP=vendor-hash` skips it for one commit. CI's `nix build` stays the gate on every forge. The skeleton's `flake.nix` carries the script's placeholder (`sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=`), and the `new` checklist step 3 becomes `make deps` in place of `go mod vendor`. The drift gate gets back a `flake.nix` transform that maps a tool's pinned `vendorHash` line to that placeholder, and loses its `vendor/` prefix exemption. `.gitignore` drops the `!vendor/**` re-include, and the fixers and gofumpt drop `^vendor/` from their excludes. Rationale: T36 rejected hardening the re-pin discipline because the paste ritual was the failure mode; the script removes the ritual, which was T36's whole argument. T36's cost is in git: clast's `vendor/` is 228 MB in 1,839 files (`modernc.org/sqlite` 146 MB, `modernc.org/libc` 71 MB), and the source tool's removal deleted 2,633 files. The fleet already split on it: wip, the reference implementation, never vendored and re-pins by hand (its `5b627b9` is T36's incident again: a dependency update without a re-pin broke `nix build` in CI), while ky and the source tool run the script. The hook's cost is measured: with the placeholder, nix cannot reuse a stored fetch, so every run downloads every module — about 1 s for a private GitLab tool (4 modules) and 4.5 s for ky (59 modules, SQLite included) on a fast network, and nothing on a commit that leaves `go.mod` and `go.sum` alone. One property of T36 is lost: a missed `go mod vendor` broke a local `go build` at once, while a stale hash breaks only `nix build`; the hook and CI cover that gap. Fleet adoption is tracked as a backlog entry in each tool (lds, clast, toolsmith, wip and the private tools) and need not land at once. Scope: decision record and skeleton change, no contract clause, same posture as T36. Out of scope: a tool with a private module dependency, which a fixed-output fetch cannot download; that tool may vendor as a recorded exception (the source tool did, until Ky went public), decided when it happens.

---

## Notes

Rejected: keeping T36 (the size cost lands on every SQLite tool, and three repos already refuse it); choosing by size for each tool (T34 and T36 rejected per-tool postures, because the drift gate compares the skeleton byte for byte and every exception becomes permanent drift); gomod2nix (a second tool and a generated file to keep in step, for a hash that the script already computes).

- Supersedes [ADR-0016](0016-commit-vendor.md).

## Amendments
