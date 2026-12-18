# ADR-0023: Toolsmith concepts live under a reserved `plumbing toolsmith` group

**Status**: accepted

**Date**: 2026-12-18

**Decision-Makers**: the toolsmith owner.

## Context

C8.4 (ADR-0014) gives every shape a plumbing document verb with the
shape's name. `<tool> <shape>` is the shape, and `<tool> plumbing <shape>`
is its document. C8.4 also reserves each shape name inside `plumbing` for
that document and for nothing else. C8.1 requires an asset-resolving
verb, but no clause names it, so each tool picks its own name.

This rule makes a shape take the best name of a domain verb. When a tool
has a write verb and a shape with the same name, the tool must rename one
of them. Two tools have done this so far:

- **xwf** needs the write `plumbing start` and the shape `start`. Its
  proposal for one name per transition (xwf ADR-0007, proposed) gives
  the writes and the shapes the same names (`start`, `request-review`,
  `pick`). Under flat C8.4 it cannot have both. Today it uses invented
  names to avoid the collision: the document `handoff` beside the write
  `ready`, and `rework` beside `rework-done`.
- **xmr** avoided the same collision with names. It has the write
  `verdict` beside the `review` shape, and `reply` and `respond` beside
  `feedback`.

A generic token does not solve the problem, because generic words are domain words:

- **lds** has top-level domain groups `shape` (`scan`, `validate`,
  `extract`, `close`) and `asset` (`export`, `update`). A generic token
  such as `plumbing shape` would collide with lds on the day that lds
  draws the C8.3 boundary.
- **wip** has the domain verbs `plumbing start`, `brief`, `status` and
  `sync`.

The cost is a naming rule that pushes invented names onto the domain
verbs. A domain verb gives up its best name to a document that only a
flow calls.

## Decision

1. Directly under `plumbing`, the token `toolsmith` is reserved for
   toolsmith concepts. Its members are `shape <shape>` and
   `asset <name>`. A later clause may add members. A domain verb never
   uses the token.
2. A tool uses one of two layouts. The **flat** layout is C8.4 as it
   stands. The **grouped** layout puts the shape documents and the
   asset verb under `plumbing toolsmith`. Each shape document is its
   own verb. The asset-resolving verb takes `<name>` as an argument.
3. In the grouped layout, C8.4's reservation of shape names inside
   `plumbing` ends. A domain verb may carry a shape's name. C8.5's "one
   concept per shared name" still holds, because the document and the
   write no longer share a name.
4. A tool must use the grouped layout when a `plumbing` verb would have
   the same name as one of its shapes, or when the tool ships its first
   shape. A tool that the skeleton makes uses the grouped layout once the
   skeleton ships a `plumbing` tree. The skeleton ships none today. Any
   other tool may move at any time.
5. When a porcelain verb and a shape share a name, the porcelain verb
   keeps the top-level name. The tool delivers the shape in its skill
   form only. This amends C8.1's two forms for that case.
6. A tool that moves keeps each old spelling as a hidden command for at
   least one release, with Cobra's `Deprecated` message on stderr. The
   manifest leaves hidden commands out, so it never projects the
   aliases. A domain verb that now takes an old spelling wins, and the
   tool does not keep that spelling.
7. In the grouped layout, the skill form reads its flow through
   `<tool> plumbing toolsmith asset flows/<shape>.md`. In the flat
   layout, it reads its flow through the tool's own asset-resolving verb.
8. The reserved token is `toolsmith`. The owner chose a clear word over a
   short one, for the T31 reason: only flows and scripts type these
   commands.
9. This is contract v1.12 (C8.1 and C8.4 amended, C8.6 added). The change is
   additive: the flat layout stays valid in v1, so no tool must cut a
   release. This ADR does not retire the flat layout.

Example from xwf, the first tool to adopt the grouped layout:
`xwf plumbing start` is the write, and `xwf plumbing toolsmith shape start`
is the document of the `start` shape.

## Consequences

### Positive

- A domain verb keeps its best name, whatever the shapes are called.
- A flow's step 1 and its asset reads have a stable place that does not
  depend on the domain.
- The asset-resolving verb has one name in every grouped tool.
- The change is additive, so every tool conforms with no change.

### Negative

- The contract has two layouts until a later version retires the flat
  one. A reader must know which layout a tool uses.
- A moving tool must keep hidden, deprecated aliases for at least one release.
- Each flow in a moving tool needs an edit, and the skill form needs a
  new projection.

### Neutral

- `toolsmith doc CONTRACT.md` serves the new text with no other change,
  because `contract.go` embeds the file.
- Before this change, the checker audited no C8 clause. The same change
  adds an audit of C8.4 and C8.6 for a repo with `assets/flows/`, and the
  **[check]** marks.

---

## Notes

Rejected:

- Use `plumbing shape <x>` for every document. `shape` is a real domain
  noun: lds has a top-level `shape` group.
- Move only the colliding documents. This makes a mixed layout, and a
  flow's step 1 has no stable place.
- Rename the writes, which is the status quo. It pushes invented names
  onto the domain verbs (`verdict`, `handoff`).
- Use a short token (`ts`, `tk`). T31 rejected short labels on the
  merits, and only flows type these commands.

- Amends [ADR-0013](0013-shapes.md), [ADR-0014](0014-plumbing-namespace.md)
  and C8.1 (one case) and C8.4.
- Related to [ADR-0015](0015-verb-pairs.md).

## Amendments
