# toolsmith commands

**Date**: 2026-12-18

## Overview

This page summarizes the toolsmith commands that users run.

## Common settings

### `toolsmith new`

Creates a new tool from the skeleton. `--forge gitlab` with `--module`
makes a GitLab tool. Example: `toolsmith new my-tool --dir ~/Code/my-tool`.

### `toolsmith check`

Audits a tool repo against the mechanical clauses of the contract. The
path defaults to the current directory. Example:
`toolsmith check ~/Code/wip`.

### `toolsmith doc`

Lists the contract, the playbook and the handoff kit, or prints one.
Example: `toolsmith doc playbook/intake.md`.

### `toolsmith install` and `toolsmith doctor`

`install` projects toolsmith into each detected agent harness. `doctor`
reports stale or drifted projections. Run `toolsmith install` again after
each upgrade.

## Examples

```
toolsmith doc
toolsmith new my-tool --dir ~/Code/my-tool
toolsmith check ~/Code/my-tool
```

---

**Full detail**: [engineering/reference/cli.md](../../engineering/reference/cli.md)
