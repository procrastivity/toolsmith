# toolsmith check

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

`toolsmith check` audits a tool repo against the mechanical (`[check]`) clauses of CONTRACT.md.

**Related Documents**:

- [ADR-0010](../decisions/0010-derived-conformance.md): conformance is derived from what the checker audits.
- [Chassis errors and exit codes](chassis.md): the `check.findings-present` verdict.
- [binary port spec](../implementation/binary-port-spec.md) and [binary parity divergences](../implementation/binary-parity-divergences.md).

---

## Behavior

### Report shape

Former ID: T21.

The conformance checker reports findings by clause ID, flat, exhaustively, exit 0/1 — the same shape as a tool's `doctor` (C4.7).
