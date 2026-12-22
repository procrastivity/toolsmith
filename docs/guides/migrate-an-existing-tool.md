# Migrate an existing tool

**Date**: 2026-12-18

## Goal

Convert something that exists into a procrastivity-style tool: a Claude
skill, a plugin, a marketplace entry, an output style, or scripts around
a prompt.

## Prerequisites

- toolsmith on your `PATH` ([Install toolsmith](../install.md)).

## Steps

1. Classify what you have. The intake playbook maps each part to a
   contract slot, and tells you what to ask the owner when it is not
   sure:

   ```
   toolsmith doc playbook/intake.md
   ```

2. Run the staged conversion:

   ```
   toolsmith doc playbook/migrate.md
   ```

   When revising discovery, use the
   [retrofit checklist](../../assets/playbook/retrofit-discovery.md) to
   preserve existing entry points and safety rules:

   ```
   toolsmith doc playbook/retrofit-discovery.md
   ```

3. Optional: run the conversion from its own planning sidecar. Create the
   sidecar from the handoff kit, and seed the session with CONTRACT.md,
   the playbook page for your entry mode and the handoff:

   ```
   toolsmith doc handoff-kit/sidecar-README.md
   toolsmith doc CONTRACT.md
   ```

## Result

Run `toolsmith check` in the converted tool. A clean run means "clean
against the clauses that the checker audits", not "conforms to the
contract".
