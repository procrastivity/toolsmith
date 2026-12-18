# ADR-0011: The binary serves the contract, playbook and kit through toolsmith doc

**Status**: accepted

**Date**: 2026-09-11

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T28. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

The binary serves CONTRACT.md, the playbook and the handoff-kit through `toolsmith doc [path]`, a plumbing verb, and shipped prose names them by doc name (`playbook/intake.md`), never by repo path (*doc-verb step-01*). CONTRACT.md is embedded from the repo root and served only from the compiled copy, because it is the spec this binary's `check` audits against, not tunable behavior (C5.1); for the same reason it stays out of the manifest's asset list. The playbook and the kit are assets already, so they resolve through the asset chain. Found when `clast-conversion` set out to dogfood the installed binary: the skill promised the playbook "without cloning anything", but no verb read it, only the nix package wrote it to disk, and the contract did not ship.

---

## Notes

Rejected: a C4.9 data dir (install, stamp and drift machinery for a need that a stdout reader covers); references inside the claude-code skill (they reach one harness); moving CONTRACT.md under `assets/` (about 50 references name it at the root); a second copy behind a drift test (one copy, per the handoff-kit).

## Amendments
