# ADR-0009: Contract versioning

**Status**: accepted

**Date**: 2026-09-09

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T20. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

Contract versioning: additive clauses bump the minor, breaking changes bump the major. Tools pin the version they conform to in their manifest.

---

## Notes

- Amended by [ADR-0010](0010-derived-conformance.md).

## Amendments

### 2026-09-10 - The minor moves to the clause history

Amended by T24 ([ADR-0010](0010-derived-conformance.md)): the minor lives in CONTRACT.md's clause history, and the version a tool declares carries the major alone.
