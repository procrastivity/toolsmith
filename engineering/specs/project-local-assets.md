# Project-local assets

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

A tool may let a named runtime reader take a known shipped asset from one selected project root, ahead of the normal asset chain (C5.5).

**Related Documents**:

- CONTRACT.md C5.1 and C5.5.

---

## Behavior

### The optional C5.5 capability

Former ID: T38.

Project-local asset reads are an optional C5.5 capability, not a new default chain (*repository-local-assets step-04*). A selected exact root enables only named runtime readers for known shipped assets at `<root>/.<tool>/assets/<name>`, ahead of the unchanged XDG → share → embedded chain. `Resolve`, the no-flag path, config, `Tree`, catalogs, manifests/digests, generated and installed harness bytes, doctor and stamps remain independent; local files are read-only inputs and live edits affect the next opted-in read. The generated-tool proof covers explicit root/nested/two-root selection, edits, fallback, and unchanged shipped/installed identity; resolver coverage establishes strict refusal behavior. Existing tools need not implement the capability, and a checker presence heuristic would confuse a declaration with behavior (T24). This additive clause moves CONTRACT.md to v1.6 under T20 while manifests remain `toolsmith/v1` and the manifest schema stays unchanged. This step does not perform a full C3.10 reconciliation, so `contractReconciledMinor` is left untouched. Rejected: Git/cwd/environment discovery, project-only catalog entries or tree merging, and applying project selection to admin or installation paths.
