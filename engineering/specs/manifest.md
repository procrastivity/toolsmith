# The manifest

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

The manifest is the machine-readable self-description that every tool emits (C3). This page records the fields that the register decided.

**Related Documents**:

- [ADR-0005](../decisions/0005-manifest-and-stamp.md): the manifest and the stamp.
- [ADR-0010](../decisions/0010-derived-conformance.md): conformance is derived.
- [ADR-0015](../decisions/0015-verb-pairs.md): the `alias-of` field.

---

## Behavior

### `manifest_digest`

Former ID: T7.

The manifest carries a self-committing `manifest_digest` (C3.4), adopted from duo: it makes the manifest a comparable identity.

### The declared contract version

Former ID: T8.

The manifest declares its contract version (`"contract": "toolsmith/v1"`, C3.6), so conformance is read from the tool, not asserted from memory.

### Verb `usage`

Former ID: T23.

The manifest records each verb's positional-argument usage verbatim from its declaration (`usage`, C3.8), never parsed into structure. Found in toolsmith's own conversion: the first two verbs with a meaningful positional rendered in the generated claude-code skill as bare verb names, so an agent reading the projection could not tell that `new` requires one. The angle/bracket convention the declaration uses is enforced by nothing, so splitting it into fields would be inventing structure — C3.7's prohibition applied to arguments.

### `contractReconciledMinor`

Former ID: T25.

A tool records the contract minor it was last reconciled against, so the checker can name the clauses added since and call the reading pass stale. This is the one consumer a minor version has: it verifies that the human pass `migrate.md` Stage 8 mandates actually ran and is current, not that the tool conforms. Self-reported like any version, but it reports a process fact ("I read the contract at v1.1") rather than a semantic claim ("I conform"), so it is hard to get accidentally wrong and it fails as visible staleness rather than silent falsehood.
