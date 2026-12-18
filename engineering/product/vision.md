# toolsmith vision

**Date**: 2026-12-18

**Status**: accepted

---

## Problem Statement

### The Scenario

procrastivity-style CLI tools are agent-friendly Go binaries that install
themselves into agent harnesses (Claude Code, Codex, Pi and others) as
generated, stamped, drift-checked skills. The shape was built once, on
purpose, for `wip`. `duo` proved it again, and `ste9` derived it again at
real cost.

### Why Existing Solutions Fall Short

| Solution | Limitation |
|---|---|
| Copy a sibling tool by hand | Each copy derives the conventions again, and the copies drift apart. |
| A shared library | It couples the tools across repositories ([ADR-0001](../decisions/0001-share-the-contract-not-a-library.md)). |

### The Gap

The conventions had no single home where a change is tracked by decision.

---

## Product Vision

toolsmith holds the contract, the playbook and the skeleton for these
tools, so that the next tool copies them and does not derive them again.
Its four commitments:

1. **One binary**: ship each tool as a single static Go binary.
2. **Assets next to the binary**: ship tunable assets next to the binary,
   not embedded in it (override → shipped default → embedded fallback).
3. **Generated harness files**: the binary emits a manifest, its
   machine-readable self-description. Every harness integration is
   generated from the manifest, stamped and drift-checked. Only the
   per-harness judgment prose is written by hand.
4. **Two-step install**: put the binary on `PATH`, then run
   `<tool> install <harness>` to project it into each harness.

The normative text is [CONTRACT.md](../../CONTRACT.md). Its clauses are
numbered, and the checker and the code comments of each tool cite them.

---

## Core Concepts

### The contract

The versioned cross-tool rules in CONTRACT.md. It changes only through an
ADR ([ADR-0021](../decisions/0021-engineering-track-records.md)), and its
version follows [ADR-0009](../decisions/0009-contract-versioning.md).

### Entry modes

A conversion either migrates something that exists (a Claude skill, a
plugin, an output style, scripts around a prompt) or bootstraps a new
tool with no legacy. The playbook has a path for each.

### The fleet

The tools that follow the contract. [TOOLS.md](../../TOOLS.md) lists each
public tool, its contract version and its status.

---

## Non-Goals

- **A shared library**: tools share the contract, not code
  ([ADR-0001](../decisions/0001-share-the-contract-not-a-library.md)).
- **Per-tool notes in this repo**: each tool keeps its own
  `.toolsmith/backport.md` and `.toolsmith/feedback.md`
  ([Fleet audit](../specs/fleet-audit.md)).

---

## Success Criteria

- [ ] TODO: state how the project measures success.

---

## Glossary

See the [Glossary](glossary.md).

---

## Related Documents

- [toolsmith overview](../architecture/overview.md)
- [Porcelain and plumbing lineage](porcelain-plumbing-lineage.md)
