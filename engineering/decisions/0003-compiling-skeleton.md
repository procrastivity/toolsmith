# ADR-0003: The skeleton is a compiling Go module

**Status**: accepted

**Date**: 2026-09-09

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T4. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

The skeleton is a compiling Go module using `toolname` / `TOOLNAME` / `toolnameerr` as placeholders, instantiated by `contrib/new-tool.sh`. A compiling skeleton can be smoke-tested green; a text-template one rots silently.

---

## Notes

- Related to [The manifest](../specs/manifest.md).

## Amendments
