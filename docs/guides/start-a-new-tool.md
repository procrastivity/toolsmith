# Start a new tool

**Date**: 2026-12-18

## Goal

Create a new procrastivity-style tool from the toolsmith skeleton, with no
legacy code to migrate.

## Prerequisites

- toolsmith on your `PATH` ([Install toolsmith](../install.md)).
- git with an author and committer identity.

## Steps

1. Read the bootstrap playbook:

   ```
   toolsmith doc playbook/bootstrap.md
   ```

2. Create the tool. For a GitHub tool:

   ```
   toolsmith new my-tool --dir ~/Code/my-tool
   ```

   For a self-hosted GitLab tool, give the module path:

   ```
   toolsmith new my-tool --forge gitlab --module gitlab.example.com/team/my-tool
   ```

   To instantiate in a mostly-bare directory that exists, run
   `toolsmith new` in it with no name.

3. Follow the checklist that `new` prints.

   Before filling skill assets, choose how users and agents reach the work:

   ```
   toolsmith doc playbook/author-discovery.md
   ```

   The [author discovery playbook](../../assets/playbook/author-discovery.md)
   covers entry modes, grouped command names and on-demand guidance. These
   are author decisions; the starter does not generate the proposed runtime
   reader or choose invocation modes for you.

## Result

Run the contract audit in the new tool. It prints the findings, or
"no findings" when the mechanical clauses hold:

```
toolsmith check ~/Code/my-tool
```

---

For every flag of `new`, see the [toolsmith CLI](../../engineering/reference/cli.md).
