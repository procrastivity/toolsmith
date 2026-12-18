# ADR-0021: Toolsmith's design records live in the engineering track

**Status**: accepted

**Date**: 2026-12-18

**Decision-Makers**: the toolsmith owner.

## Context

Before this decision, toolsmith kept its design records in three places:

- `DECISIONS.md`, a table with one row for each decision (T1–T54). Many
  rows had grown to several hundred words, with the reasons, the
  amendments and the rejected options inline.
- `docs/<matter>/`, the Matter records that C7.1 and C7.2 require: the
  decisions, the port spec and the parity divergences of each Matter.
- `docs/install.md`, the user install guide.

So `docs/` held user documentation and engineering records side by side.
toolsmith now uses the lds layout: `docs/` is the user track and
`engineering/` is the engineering track, in layers. C7.1 and C7.2 named
only `docs/<matter>/`, so a tool with this layout could not conform.

## Decision

1. Toolsmith's decisions are ADRs in `engineering/decisions/`. A new
   decision is a new ADR, cited as `ADR-NNNN`. CONTRACT.md changes only
   through an ADR. The register entries became ADRs or sections of the
   page of their subject. The IDs T1–T54 stay valid citations, and
   [Former IDs](../reference/former-ids.md) maps each ID to its page.
2. CONTRACT.md v1.11 amends C7.1 and C7.2. A tool whose engineering
   documentation is in an `engineering/` track keeps a Matter's decisions
   at `engineering/implementation/<matter>-decisions.md` and its port
   spec at `engineering/implementation/<matter>-port-spec.md`.
   `docs/<matter>/` stays valid for every other tool.
3. Toolsmith's own Matter records move to `engineering/implementation/`.
   Code comments cite them at their new paths. The skeleton's comments
   cite contract clauses, because a generated tool has no copy of
   toolsmith's records.

## Consequences

### Positive

- `docs/` holds only user documentation.
- Each decision has its own page, with its status, date and amendments.
- The amendment is additive (T20). Every existing tool conforms with no
  change.

### Negative

- A T-number citation in code now goes through the Former IDs page.
- The playbook names two locations for a Matter record.

### Neutral

- `contractReconciledMinor` does not move (T38).

---

## Notes

Rejected:

- Keep `docs/<matter>/` for toolsmith's own records. It mixes the user
  track with engineering records.
- Replace `docs/<matter>/` in C7.1 and C7.2 with the engineering path.
  That is a breaking change, and every existing tool would have to move
  its files (ADR-0001: no cross-repo coupling).
- Keep `DECISIONS.md` beside the ADRs. A decision would then have two
  homes.

- Amends [ADR-0006](0006-port-specs-are-committed.md).
- Related to [ADR-0009](0009-contract-versioning.md).

## Amendments
