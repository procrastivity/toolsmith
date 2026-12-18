# Harness projection

| # | Decision |
|---|---|
| T10 | Splice targets are a ratified install-target class (C4.8): marker blocks for text, gjson/sjson surgical edits for JSON, one-time backup, byte-golden tests. From ste9's CLAUDE.md/settings.json work. |

| T11 | Emit-only targets are a ratified install-target class (C4.8): render for pasting, install nothing, stamp nothing. From ste9's desktop target. |

| T12 | Per-target variant flags are permitted where targets genuinely differ (C4.8), shaped `--<asset> <target>=<variant>,...`. From ste9's register variants. |

| T13 | A materialized data dir is a ratified artifact class (C4.9): write-side, stamped, drift-checked, distinct from the read-side asset chain. From ste9's greppable references. |

| T27 | C4.4's "hand-written content" means prose. The fixed template text a generator writes around manifest fields (headings, labels, and format strings such as claude-code's `plugin.json` description suffix) is generated output, and it stays in code (*contract-v1-2-reconcile step-11*). A clarification, not a new requirement, so it takes no clause-history row (T20). Found in toolsmith's own reconciliation pass, which read the suffix as a C4.4 divergence. A format string is not tunable prose (C5.1), and an override of one could make the generated file invalid. The skill description is prose, so it moved to an asset. |
