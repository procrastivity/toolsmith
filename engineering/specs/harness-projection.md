# Harness projection

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

A tool projects itself into each agent harness as generated, stamped and drift-checked files (C4). This page records the install-target classes that the contract ratified, and the rule for generated template text.

**Related Documents**:

- [ADR-0004](../decisions/0004-six-drift-states.md): the drift vocabulary.
- [ADR-0008](../decisions/0008-one-worked-harness-target.md): the skeleton ships one worked target.
- [ADR-0018](../decisions/0018-component-ownership.md): component plans.

---

## Behavior

### Splice targets

Former ID: T10.

Splice targets are a ratified install-target class (C4.8): marker blocks for text, gjson/sjson surgical edits for JSON, one-time backup, byte-golden tests. From ste9's CLAUDE.md/settings.json work.

### Emit-only targets

Former ID: T11.

Emit-only targets are a ratified install-target class (C4.8): render for pasting, install nothing, stamp nothing. From ste9's desktop target.

### Per-target variant flags

Former ID: T12.

Per-target variant flags are permitted where targets genuinely differ (C4.8), shaped `--<asset> <target>=<variant>,...`. From ste9's register variants.

### Materialized data dirs

Former ID: T13.

A materialized data dir is a ratified artifact class (C4.9): write-side, stamped, drift-checked, distinct from the read-side asset chain. From ste9's greppable references.

### Doctor text and fixes

The text of `doctor` groups harnesses by state, and `--json` stays flat and exhaustive (C4.7, [ADR-0024](../decisions/0024-the-text-of-doctor-groups-findings-by-harness.md)). `internal/textui` holds the format (`RenderReadout`) and nothing about one tool, and `internal/verbs/doctor/text.go` joins each target with its findings. A finding that no harness row shows gets a row of its own, so a check that a tool adds always reaches the text.

A `fix` repairs the whole target when followed. For a tree target, `install --force` deletes no added file, so `internal/checks/drift.go` finds what it leaves behind, and the fix names it. For a component target, `--force` replaces the whole owned scope, but it does not repair an invalid receipt, so an `incompatible` one has no fix.

### Retired files in a tree target

`install` removes a file that the old stamp lists and the new output does not contain, only while its content matches the stamp (C4.6, `harness.RemoveRetired`). An edited retired file stays, and `doctor` names it.

### Fixed template text is generated output

Former ID: T27.

C4.4's "hand-written content" means prose. The fixed template text a generator writes around manifest fields (headings, labels, and format strings such as claude-code's `plugin.json` description suffix) is generated output, and it stays in code (*contract-v1-2-reconcile step-11*). A clarification, not a new requirement, so it takes no clause-history row (T20). Found in toolsmith's own reconciliation pass, which read the suffix as a C4.4 divergence. A format string is not tunable prose (C5.1), and an override of one could make the generated file invalid. The skill description is prose, so it moved to an asset.
