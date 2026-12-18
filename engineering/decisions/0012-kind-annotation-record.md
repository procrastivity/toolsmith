# ADR-0012: The kind annotation carries the determinism axis alone

**Status**: accepted

**Date**: 2026-09-15

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T29. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

C3.2's retroactive decision record — the entry the extracted v1.0 body never had (*porcelain-plumbing-ratify step-01*). The kind annotation carries the determinism axis alone — `plumbing`, `llm`, `control-plane` — and it stands unchanged. Its phrase "the porcelain/plumbing split" is narrower than the words suggest. In clast, the concept's source, porcelain named the public user API: a workflow shape shipped in two lockstep delivery forms, CLI verb and harness skill. That audience meaning was dropped in three steps: the ancestral architecture doc reframed porcelain in the git sense, as hand-written surfaces whose drift generation should eliminate; wip D47/D53 reassigned the word to the transport axis; the contract then inherited wip's package comment verbatim — the mechanism without the rationale — and C3.2 became the definition of a concept it was only the enforcement point of. The cost is measured (engineering/product/porcelain-plumbing-lineage.md, 04de830): ninety annotated verbs across four tools, every one `plumbing`, the other kinds exercised only by test fixtures; and in old clast, flow logic that lived in only one delivery form drifted invisibly (a stale inlined brief prompt, a never-built retro skill). The dropped audience axis returns as surface structure, never as a kind change: the shape clause and the `plumbing` namespace, proven in the clast conversion (clast-reboot SURFACE.md V1–V12, owner decisions S8–S10) and ratified by this Matter's later steps.

---

## Notes

- The research behind this record is [Porcelain and plumbing lineage](../product/porcelain-plumbing-lineage.md).

## Amendments
