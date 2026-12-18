# Chassis errors and exit codes

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

The chassis maps errors to exit codes (C2.4) and names each error with a dotted code under five prefixes (C2.5). This page records the two sanctioned extensions and why they exist.

**Related Documents**:

- [ADR-0001](../decisions/0001-share-the-contract-not-a-library.md): every tool copies the chassis.
- [toolsmith check](check.md): the verdict code that `check` returns.

---

## Behavior

### `exitcode.Silent`

Former ID: T5.

`exitcode.Silent` is part of the chassis contract (C2.4). Ratified from ste9: a byte-parity verb cannot let the error renderer own its stderr.

### The `<verb>.findings-present` verdict code

Former ID: T26.

C2.5 sanctions exactly one error code outside its five prefixes: `<verb>.findings-present`, exit 1, for a verb whose run completed and whose own findings are the verdict (`doctor` under C4.7, `check` under T21). The findings stay on stdout as the payload, which C2.2 now names as its one exception (*contract-v1-2-reconcile step-05*). A verdict is not a failure of the verb, so no prefix names it. The form mirrors C2.4's one sanctioned extension, `exitcode.Silent`. Every existing tool already emits `doctor.findings-present`, so the additive form (v1.2) keeps them conformant with no cross-repo change (T2). Rejected: `validation.findings-present`, which bends a prefix wip uses 86 times for input checks, and forces a rename in every tool for no gain in meaning.
