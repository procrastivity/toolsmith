# ADR-0015: Verb pairs and the alias-of manifest field

**Status**: accepted

**Date**: 2026-09-16

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T32. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

Verb pairs and the `alias-of` manifest field are ratified (C8.5, C3.9, v1.4; *verb-pairs-ratify*). Where the C8.3 boundary stands, a verb may register in both trees when both audiences need it; three questions decide placement — does a human type it unprompted, does a skill or script call it for its own operation, and when both are yes, is the deliverable the same for both audiences. Same deliverable → an alias pair: one implementation, one constructor registered twice, identical flags, output, schema, and kind, with a golden test pinning byte-sameness and diagnostics canonicalizing to the plumbing spelling. Different deliverable → a split pair: the top-level member is the finished, human-sized form, the plumbing member the deterministic substrate it is built on; the pair splits on the human face only — `--json` is one contract. `alias-of` lands on the porcelain member alone, naming the canonical member's qualified name; the canonical member and both split-pair members carry nothing — a different deliverable is not an alias. Ratifies clast SURFACE.md's V1 amendment (2026-09-14, owner call) after wip proved it end-to-end (D112: `wip next` byte-equals `wip plumbing next`; `wip status` splits the human face while `--json` is byte-identical), per the S10 sequencing. C4.3 gains a clarification riding the decision: the projectable set is the namespace's `plumbing`-kind members — the two axes conjoined — so a pair reaches a skill table through its canonical member alone.

---

## Notes

Rejected: `alias-of` on the canonical member (inverts a self-contained registration, and one field cannot hold several porcelain spellings); a symmetric link (drift-prone redundancy); a separate pairs section in the manifest (a parallel registry, the failure mode the annotation-on-command mechanism exists to avoid); hiding the porcelain member from the manifest (C3.1's self-description must stay complete).

- Extends [ADR-0014](0014-plumbing-namespace.md).

## Amendments
