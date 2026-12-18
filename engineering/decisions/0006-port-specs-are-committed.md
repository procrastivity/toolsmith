# ADR-0006: Port specs are committed in the repo

**Status**: accepted

**Date**: 2026-09-09

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T14. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

Port specs live at `docs/<matter>/port-spec.md`, committed (C7.2). ste9's port spec stranded in an ephemeral scratchpad while shipped comments cited it.

---

## Notes

- Port specs in this repo: [binary port spec](../implementation/binary-port-spec.md).

## Amendments

### 2026-12-18 - The engineering track is a second location

CONTRACT.md v1.11 lets a tool with an `engineering/` track keep its port
spec at `engineering/implementation/<matter>-port-spec.md`. See
[ADR-0021](0021-engineering-track-records.md).
