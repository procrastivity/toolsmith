# The handoff kit

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

The handoff kit, `assets/handoff-kit/`, holds the templates for a conversion that runs from its own planning sidecar. `toolsmith doc handoff-kit/sidecar-README.md` prints its guide.

**Related Documents**:

- [ADR-0011](../decisions/0011-doc-verb.md): the binary serves the kit.

---

## Behavior

### Model and medium

Former ID: T22.

`assets/handoff-kit/` states its model separately from its medium. `HANDOFF.md` and `SEED-CARDS.md` are always files in the sidecar; the Matter register and the workplans are model, and live in `workplans/<slug>.md` when the conversion has no tracker or in the tracker when it has one, with the sidecar naming which. The kit borrowed wip's vocabulary and wip's filesystem together — a conversion run without a tracker needs the directory, and one run with a tracker needs the tracker to be the single copy.
