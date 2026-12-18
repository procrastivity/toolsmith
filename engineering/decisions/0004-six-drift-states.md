# ADR-0004: Drift vocabulary is the six states

**Status**: accepted

**Date**: 2026-09-09

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T6. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

Drift vocabulary is duo's six states — `current, missing, stale, modified, unowned_conflict, incompatible` (C4.5). wip's per-file added/removed/changed is the floor and maps in.

---

## Notes

- The chassis design of the six states is in [contract-v1-2-reconcile decisions](../implementation/contract-v1-2-reconcile-decisions.md).

## Amendments
