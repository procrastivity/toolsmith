# ADR-0014: The plumbing namespace is the audience boundary

**Status**: accepted

**Date**: 2026-09-15

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T31. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

The `plumbing` namespace is the audience boundary (C8.3–C8.4, v1.3; *porcelain-plumbing-ratify step-03*). One binary; bare `--help` shows only porcelain; the substrate is `<tool> plumbing <verb>`; the manifest records qualified names under C3.8. Shape names reuse across the boundary — `<tool> <shape>` is the shape, `<tool> plumbing <shape>` its deterministic document — which dissolves invented sibling names like draft-1 clast's `retro-data`. The label was challenged (`plumb`, `pb`) and kept: the token argument dissolved on inspection (all three tokenize to ~1 token in command position), and `plumbing` is the exact C3.2 kind string and the git term of art (lineage doc §7). Ratifies the substance of clast SURFACE.md V1–V3 and V8 (owner decision S8) after the conversion proved it in use, per S10. Scope: a tool that ships shapes draws the boundary; retrofitting an existing flat surface (the wip back-port sketch, lineage doc §6.4) is that tool's own decision and is deliberately not decided here.

---

## Notes

Rejected: a second binary (`<tool>-plumbing`, the bash architecture) — it breaks the one-binary posture and strains C1.2/C3.1/C4.1 (two stamps, two versions, manifest ownership) for a wall barely taller than the namespace.

- Related to [ADR-0012](0012-kind-annotation-record.md) and [ADR-0013](0013-shapes.md).

## Amendments

### 2026-12-18 - The grouped layout ends the shape-name reservation

CONTRACT.md v1.12 amends C8.4. The rule that a shape name is reserved inside `plumbing` now describes the flat layout only. In the grouped layout, the documents live under `plumbing toolsmith shape <shape>`, and a domain verb may carry a shape's name. See [ADR-0023](0023-toolsmith-concepts-live-under-a-reserved-plumbing-toolsmith-group.md).
