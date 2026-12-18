# ADR-0018: Component plans own complete files in shared roots

**Status**: accepted

**Date**: 2026-12-06

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T40. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

Optional component plans add explicit complete-file ownership in shared roots alongside exclusive trees. One compiled plan drives all lifecycle verbs; allowed current/historical paths, root bindings and private independently versioned XDG_STATE receipts bound ownership. Shared neighbors never enter drift or removal. Force may overwrite desired regular files and receipted supported retirements, never invalid evidence or symlinks; uninstall gains no force. Durable pending records, explicit same-verb recovery and local same-target locks make partial operations diagnosable without claiming a multi-root transaction. C4's extension is v1.7; legacy tree-only stamps/behavior and command manifest schema remain unchanged.

---

## Notes

Rejected: owning a shared parent, receipt-authorized arbitrary paths, automatic retries/migration, a global ownership service and consumer-specific upstream targets.

- The implementation record is [Shared-directory ownership decisions](../implementation/shared-directory-ownership-decisions.md).

## Amendments

### 2026-12-11 - An absent component owns nothing

T45 narrows the receipt rule for a component that a newer release adds (CONTRACT.md v1.10, C4.6). See [Component ownership](../specs/component-ownership.md).
