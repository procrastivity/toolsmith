# ADR-0010: Conformance is derived and the minor lives in the clause history

**Status**: accepted

**Date**: 2026-09-10

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T24. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

The contract's minor version lives in CONTRACT.md's clause history; the string a tool declares (C3.6) carries the major alone. Conformance is **derived** — the checker reports which clauses it audited and how they fared — rather than self-declared, and the checker's coverage is stated as partial rather than implied to be total. Measured, not assumed: nothing reads the version digits today — the oracle greps `"contract":"toolsmith/` and the port tests `strings.HasPrefix(m.Contract, "toolsmith/")`, so `toolsmith/banana` passes C3.6 as readily as `toolsmith/v1`. A declared minor would add digits no consumer reads while manufacturing the cross-repo version coupling T2 exists to prevent, and it would stay a self-report that can be wrong in both directions. Deriving instead is what T8 was actually reaching for: a self-declared version is still asserted from memory, just the tool author's. Precedent: `SchemaVersion` already answered this same question the same way, bumping only on incompatible change because every harness bakes it into its SKILL.md.

---

## Notes

- Amends [ADR-0009](0009-contract-versioning.md).
- The manifest fields that carry the version are in [The manifest](../specs/manifest.md).

## Amendments
