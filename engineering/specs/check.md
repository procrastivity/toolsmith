# toolsmith check

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

`toolsmith check` audits a tool repo against the mechanical (`[check]`) clauses of CONTRACT.md.

**Related Documents**:

- [ADR-0010](../decisions/0010-derived-conformance.md): conformance is derived from what the checker audits.
- [Chassis errors, exit codes and terminal style](chassis.md): the `check.findings-present` verdict.
- [binary port spec](../implementation/binary-port-spec.md) and [binary parity divergences](../implementation/binary-parity-divergences.md).

---

## Behavior

### Report shape

Former ID: T21.

The conformance checker reports findings by clause ID, flat, exhaustively, exit 0/1 — the same shape as a tool's `doctor` (C4.7).

### Shape documents (C8.4, C8.6)

The check audits C8.4 and C8.6 from the manifest and from `assets/flows/`.

**Scope.** The audit applies only to a repo that has `assets/flows/`. When the directory is absent or unreadable, the check reports no shape finding. When the check cannot run the manifest verb or parse its output, it reports no shape finding, because the C3 manifest findings already cover it. An empty `assets/flows/` still counts. A grouped tool with no flow still needs `plumbing toolsmith asset`. Each `assets/flows/<x>.md` file is one flow. Subdirectories and other files are not flows.

**Layout detection.** The manifest lists leaf verbs only. A tool is **grouped** when any manifest leaf verb name starts with `plumbing toolsmith `. Otherwise the tool is **flat**. Hidden commands never reach the manifest. For that reason, the old spellings that a moving tool keeps (C8.6 point 6) never count toward the layout and never cause a finding. A `plumbing <x>` group that has child verbs is not a leaf, so it is not a document verb.

**Flat layout (C8.4).** For each flow `<x>` without a verb `plumbing <x>`, the check reports:

- `` flow assets/flows/<x>.md has no document verb `plumbing <x>` ``

**Grouped layout (C8.6).** The check reports a finding for each of these cases:

- A flow `<x>` has no verb `plumbing toolsmith shape <x>`: `` flow assets/flows/<x>.md has no document verb `plumbing toolsmith shape <x>` ``
- The manifest has no verb `plumbing toolsmith asset`: `` the grouped layout has no asset verb `plumbing toolsmith asset` ``
- A verb `plumbing toolsmith shape <x>` has no flow `<x>`: `` verb `plumbing toolsmith shape <x>` has no flow assets/flows/<x>.md ``
- The verb `plumbing toolsmith shape` is a leaf with no shape name: `` verb `plumbing toolsmith shape` takes the shape as an argument; each shape needs its own document verb `plumbing toolsmith shape <x>` ``
- Any other verb under `plumbing toolsmith`: `` verb `<name>` is not a member of the reserved `plumbing toolsmith` group (shape, asset) ``

Flat findings carry the clause ID C8.4. Grouped findings carry the clause ID C8.6.
