# ADR-0013: Shapes are a contract concept

**Status**: accepted

**Date**: 2026-09-15

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T30. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

Shapes are a contract concept (C8.1–C8.2, v1.3; *porcelain-plumbing-ratify step-02*). One named workflow, defined once in a live-served flow asset (`assets/flows/<shape>.md`), delivered twice: a top-level `llm` verb, and a projected skill whose core instruction is to read the flow and follow it. The push-down rule beside it: every deterministic step a shape needs is reachable through `plumbing`-kind verbs; the verb form may hold private state, never private logic. This ratifies the substance of clast SURFACE.md V6–V7 (owner decision S9) after the conversion proved it in use — the S10 sequencing: clast proves, the contract ratifies. It restores the half of the original porcelain concept T29 records as dropped, and closes the structural gap the lineage doc names: the flow asset is the one object linking a shape's two forms, where before the halves filed under unrelated clauses and drifted invisibly (a stale inlined brief prompt, a never-built retro skill).

---

## Notes

Rejected: rendering the flow into SKILL.md at install — self-contained offline, but overrides would apply only on re-install, the same trade the asset chain already refuses; and leaving shapes tool-local — the drift was cross-tool discipline failing, which is exactly what the contract exists to make structural.

- Related to [ADR-0012](0012-kind-annotation-record.md).

## Amendments

### 2026-12-18 - A shape's document may live in a reserved group

CONTRACT.md v1.12 lets a tool serve a shape's document under `plumbing toolsmith shape <shape>`, and amends C8.1's two forms when a porcelain verb and a shape share a name. See [ADR-0023](0023-toolsmith-concepts-live-under-a-reserved-plumbing-toolsmith-group.md).
