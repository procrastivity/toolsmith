# Glossary

**Date**: 2026-12-18

**Status**: accepted

---

## Glossary

| Term | Definition |
|---|---|
| toolsmith | The name of this repo (T1). |
| chassis | The code layer inside each tool: the conventions that every verb inherits (T1). |
| manifest | A tool's machine-readable self-description of its verb surface ([ADR-0005](../decisions/0005-manifest-and-stamp.md)). |
| stamp | The install-state file that a tool writes into a harness ([ADR-0005](../decisions/0005-manifest-and-stamp.md)). |
| shape | One named LLM workflow, defined once in a flow asset and delivered as a verb and a skill ([ADR-0013](../decisions/0013-shapes.md)). |
| reserved group | The `plumbing toolsmith` group, which holds a tool's shape documents (`shape <shape>`) and its asset verb (`asset <name>`) in the grouped layout ([ADR-0023](../decisions/0023-toolsmith-concepts-live-under-a-reserved-plumbing-toolsmith-group.md)). |
| flat layout | The layout in which each shape document is `plumbing <shape>` and the tool names its own asset verb ([CONTRACT.md C8.4](../../CONTRACT.md)). |
| grouped layout | The layout in which the shape documents and the asset verb sit under the reserved `plumbing toolsmith` group ([CONTRACT.md C8.6](../../CONTRACT.md)). |
| Matter | A unit of tracked work, such as a conversion or a contract amendment. |

## Source entry

Former ID: T1.

The repo is named `toolsmith`. "Chassis" stays the name for the code layer inside each tool (the conventions every verb inherits).
