# ADR-0016: Commit vendor/ and drop the vendorHash pin

**Status**: superseded by [ADR-0020](0020-pinned-vendor-hash.md)

**Date**: 2026-09-18

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T36. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

toolsmith drops the flake's `vendorHash` pin: `vendor/` is committed whole, `vendorHash = null`, and `.gitignore` carries the `!vendor/**` re-include, chassis-wide including the skeleton (*vendor-deps step-01–step-04*). Ported verbatim from clast (`a355c925`): a fixed-output fetch's pinned hash silently invalidates on every `go.mod`/`go.sum` change, and clast's own incident — a dependency change landing without a re-pin — broke `nix build` on main and every branch cut from it. Vendoring removes the fixed-output fetch entirely, so a missed `go mod vendor` now fails loudly at compile time instead of failing the derivation with a hash mismatch nobody asked for. Completes T34's other half: `trailing-whitespace` and `end-of-file-fixer` extend to `exclude: '/testdata/|^vendor/'`, and the gofumpt hook gains `exclude: '^vendor/'`, because vendor/ carries upstream's bytes verbatim; `golangci-lint` needs no exclude, it skips `vendor/` on its own. Same T34 argument applies to fleet-wide adoption: root and skeleton configs compare byte-for-byte after substitution, so an identical posture needs no drift exemption, where a per-tool call would force a permanent `textExemption`. The skeleton's adoption also retires the drift gate's `flake.nix` transform that mapped toolsmith's pinned hash to the skeleton's `fakeHash` placeholder — both sides now say the same thing — and the `new` verb's checklist step 3 (port spec §5.2) drops the paste-the-hash instruction for `go mod vendor`, since a freshly instantiated tool would otherwise be told to expect a prompt that no longer happens. Scope: decision-record only, no contract clause; C1.6 is not extended to assert `vendorHash = null`, same posture as T33 — a contract clause, if wanted, is a separate ratification.

---

## Notes

Rejected: hardening the re-pin discipline instead (a reminder, a check) — clast's incident shows the paste ritual itself is the failure mode, not a missing safeguard around it; a per-tool opt-in rather than fleet-wide adoption, for the same reason T34 rejected it.

- Superseded by [ADR-0020](0020-pinned-vendor-hash.md).

## Amendments

### 2026-12-11 - Superseded

T44 ([ADR-0020](0020-pinned-vendor-hash.md)) supersedes this decision: `vendor/` is no longer committed, and the flake pins `vendorHash` again, kept current by `contrib/update-vendor-hash` through `make deps` and the `vendor-hash` pre-commit hook.
