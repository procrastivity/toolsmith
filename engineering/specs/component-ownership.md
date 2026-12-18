# Component ownership

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

A harness target can own complete files in a shared root through a component plan and a receipt (C4, v1.7). This page records the rule for a component that a receipt does not list.

**Related Documents**:

- [ADR-0018](../decisions/0018-component-ownership.md): component plans.
- [Shared-directory ownership decisions](../implementation/shared-directory-ownership-decisions.md).

---

## Behavior

### An absent component owns nothing

Former ID: T45.

A compiled component that is absent from an otherwise valid component receipt owns nothing when none of its destinations exist, with a CONTRACT.md v1.10 amendment to C4.6 (*added-component-receipt step-01*, owner decision: rule (b)). A `tree` component has no destination when its root is absent or empty; a `files` component has none when no `Allowed` path exists. Such a component is `missing`: doctor reports the target `stale` with "desired versus receipt: added", and a plain `install` writes the component and adds it to the receipt. When any destination exists, the receipt stays `incompatible`, as T40 has it, and `--force` still cannot authorize it. Duplicate and unknown receipt components stay `incompatible`, and doctor names the duplicate and the missing-but-present cases with distinct messages. Only the pre-mutation snapshot (doctor and the start of an operation) checks those destinations: an operation in progress writes them itself, and its pending record verifies them, so an interrupted upgrade recovers with `--recover`. Why: a release that adds a component left every install from an earlier release refusing with exit 3 until someone hand-edited the receipt (a private GitLab tool, when its next release added a skill). On such a host a new component's destinations do not exist yet, so the narrow rule fixes every real upgrade and keeps T40's rule that a receipt contradicted by disk is invalid evidence. C4.6's "a newly desired, unreceipted existing file is a conflict on upgrade" applies inside a receipted component; an absent component with content on disk is `incompatible`, not `unowned_conflict`. The amendment is additive (T20): it defines a case that C4.6 left open and narrows a refusal, and a tool without the fix still refuses safely. It adds no new `check` finding to any known tool, because each records a `contractReconciledMinor` below 9 and is already stale under C3.10; `contractReconciledMinor` is untouched (T38). Tools that carry the receipt code (ky-tavily, lds and a private GitLab tool) take the fix in their own backport (T17), named as an advisory item in the playbook's backport audit list; that GitLab tool then drops its "Adding a skill later" limit. Rejected: rule (a), where an absent component owns nothing even with content on disk, so install reports `unowned_conflict` and `--force` overwrites it, because it accepts a receipt that disk contradicts as valid evidence; recording a plan version or component list in the receipt; automatic repair of a receipt that is invalid for any other reason.
