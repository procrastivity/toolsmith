# Reconcile a tool with later contract minors

`toolsmith check` verifies marked mechanical extents. C3.10 reports whether a
tool's recorded `contractReconciledMinor` is current; it does **not** decide
whether the tool semantically conforms. A current integer is a record of a
review, not a verdict. Use this procedure when C3.10 reports a stale minor, or
when an existing tool needs a contract review for another reason.

For discovery-specific changes, read
`toolsmith doc playbook/retrofit-discovery.md`. Its proposed entry defaults
do not replace the clause-by-clause review below or authorize writes.

## Establish the review range

Read the target's actual `manifest --json` and note
`contractReconciledMinor`, its current version, and the commit being reviewed.
Read the current version and clause-history table in `toolsmith doc CONTRACT.md`.
If the field is missing, invalid, or ahead of the current contract, investigate
its provenance; do not guess a baseline. Enumerate every intervening history
row and every clause it added. Read each full clause and nearby clarifications,
including clarifications that did not add a history row. The history table is
a navigation aid, not a rule that every listed change applies to every tool;
any history-table applicability or conformance assurance is a hypothesis to
verify against actual behavior, never a verdict to inherit. For example,
one tool already in the fleet when v1.3 landed shipped an LLM-shaped
workflow as a hand-authored skill, which contradicts the v1.3 history note's
assurance that no existing tool ships that shape.

## Inspect and record each clause

For every applicable clause, inspect the real binary and source/repository; if
the target ships a skeleton, inspect a freshly instantiated skeleton too.
Record exactly one verdict per clause:

- **holds** — evidence demonstrates the applicable requirement;
- **holds with a note** — it holds, with a material qualification recorded;
- **diverges** — it does not hold; record a disposition: fix now, tracked
  follow-up (a fix the tool owes: its `.toolsmith/backport.md`; a clause that
  does not fit the tool: its `.toolsmith/feedback.md`), or explicit owner
  decision;
- **not applicable** — explain why the clause does not apply to this target.

Do not turn unresolved divergences into holds. Distinguish the scope covered
by `[check]` markers and mechanical `check --json` findings from the rest of
each clause. A clean check is useful evidence, not a semantic auto-verdict.
Capture exact code paths, commands, and relevant output rather than conclusions
alone.

For v1.7's optional C4 component targets, distinguish complete-file shared ownership from exclusive trees and splice edits. Inspect compiled current/historical scopes, private receipt format/owner/root validation, six-state component findings, no-write current output, bounded force/retirement, no-force uninstall, durable pending evidence, explicit recovery and same-target serialization. A neighboring shared file must never be a drift/deletion target. Reproduce invalid or forged out-of-scope receipts rather than treating their paths as authority. Test failure/recovery at actual mutation and receipt boundaries, including first install and post-commit cleanup, and preserve intervening edits. Use generated executables with disposable HOME/all XDG roots and at least two independent apps. A legacy tree-only target need not adopt this optional path or move its stamps.

For v1.10's C4.6 addition (T45), reproduce a component added in a later release. Install with plan N in disposable roots, rebuild the generated executable with plan N plus one tree and one file-set component, and confirm doctor `stale` with `desired versus receipt: added`, a plain install, then `current`. Confirm also that content at a new component's destination keeps the receipt `incompatible`, and that an upgrade interrupted at each mutation boundary recovers with `--recover`. A tool with only legacy tree targets records this clause as not applicable.

For v1.11's C7.1 and C7.2 addition (ADR-0021), confirm where the tool keeps its Matter records. A tool with an `engineering/` track may keep them at `engineering/implementation/<matter>-decisions.md` and `engineering/implementation/<matter>-port-spec.md`; every other tool keeps `docs/<matter>/`. Either location conforms, so the clause needs no change in a tool that already conforms.

For v1.12's C8.1, C8.4 and C8.6 change (ADR-0023), find the layout of a tool that ships `assets/flows/`. In the flat layout, each flow has a `plumbing <shape>` document verb. In the grouped layout, each flow has a `plumbing toolsmith shape <shape>` verb, the group has `plumbing toolsmith asset`, and each skill form reads its flow through `<tool> plumbing toolsmith asset flows/<shape>.md` (C8.6 point 7). Both layouts conform, so the clause needs no change in a tool that already conforms. When the tool needs a domain `plumbing` verb with a shape's name, or when it adds its first shape, it must use the grouped layout (C8.6 point 4). Use "Move to the grouped layout (C8.6)" below. In every tool that has a `plumbing` namespace, confirm that no domain verb uses the `toolsmith` token (C8.6 point 1). A tool that ships no flow records C8.4 as not applicable.

For v1.13's C4.6 and C4.7 change (ADR-0024), compare the text of `doctor` with `doctor --json`. When the text groups findings, confirm that it still shows each target that is not healthy and each finding that fails the run. When a finding carries a `fix`, follow it in disposable roots for each unsafe state, with an added file and with a retired file, and confirm that the target is then `current`. When the `install` of a tree target removes retired files, confirm that it leaves an edited one and an added one in place. A tool that prints one line for each finding and no `fix` conforms with no change.

The checker does not mechanically audit C4 ownership, deletion, serialization or recovery. Its `audited` field deliberately excludes these clauses. Files, type declarations and a clean mechanical report cannot establish their runtime safety; record the executable evidence and any untested filesystem/platform boundaries explicitly.

Use a committed `docs/<matter>/decisions.md` (in a tool with an
`engineering/` track, `engineering/implementation/<matter>-decisions.md`,
or the receiving repository's equivalent review record) for verdicts and
dispositions. Cite the contract
version and commit reviewed. Put actual reproduction, binary invocations,
checks, and output in `evidence/` as required by C7.1 and C7.3.

| Clause | Applicability / verdict | Evidence (path, command, output) | Divergence disposition / owner |
| --- | --- | --- | --- |
| Cx.y | applicable / holds, holds with a note, diverges, or not applicable (why) | exact path or command and observed result | fix now, tracked follow-up (`.toolsmith/backport.md` or `feedback.md`), owner decision, or — |

### Example enumeration (not verdicts)

For a hypothetical review from v1.2 to v1.5, enumerate the intervening rows:

- v1.3: C8.1–C8.4 (T30, T31)
- v1.4: C8.5, C3.9 (T32)
- v1.5: C3.10 (T25)
- Also read the C4.3 clarification even though it introduced no new history
  row, and assess applicability independently.

These are clauses to investigate, not findings that the hypothetical tool
holds or diverges. In the toolsmith checkout,
`engineering/implementation/contract-v1-2-reconcile-decisions.md` §2 and
`evidence/2026-09-11-contract-v1.2.md` are worked examples. Installed
users without that checkout still have this complete guide and the contract
available through `toolsmith doc`.

## Verify before recording a new minor

Run relevant tests, the tool's self-check, and fresh-skeleton checks where
appropriate. Only after the review record and supporting evidence exist should
you update the target's `contractReconciledMinor` and any assertions or fixtures
that pin it. Then rerun `toolsmith check`. A clean check alone never authorizes
the integer bump; if divergence remains, record its disposition and state any
unresolved conformance claim accurately.

## Move to the grouped layout (C8.6)

Use this procedure when a tool moves from the flat layout to the grouped
layout. C8.6 point 4 says when a tool must move. Any other tool may move at
any time. A tool that adds its first shape starts in the grouped layout. It
skips step 4.

1. Add the `plumbing toolsmith` group with two members: `shape` and `asset`.
2. Move each document constructor under `shape`. Make one leaf verb for each
   shape: `plumbing toolsmith shape <x>`. Move the asset verb to
   `plumbing toolsmith asset <name>`. The `<name>` is a positional argument.
   The `asset` verb has no subcommands.
3. When a porcelain verb has a shape's name, remove that shape's verb form and
   keep its skill form (C8.6 point 5).
4. Keep each old spelling (`plumbing <shape>` and the old asset verb) for at
   least one release. Set `Hidden: true` and Cobra's `Deprecated` message on
   it. The manifest skips only `Hidden` commands. When a domain verb now takes
   an old spelling, do not keep that spelling. The domain verb wins.
5. Edit each flow. Make step 1 call `plumbing toolsmith shape <x>`, and make
   every asset call use the new path.
6. Change each skill form's source so that it reads its flow through
   `<tool> plumbing toolsmith asset flows/<shape>.md` (C8.6 point 7).
   Regenerate the projection and its golden files. Update the tests and docs
   that name the old paths.
7. Run `<tool> manifest --json`. Confirm that each new verb is listed and that
   no old spelling is. Run `toolsmith check`. Record the move in
   `.toolsmith/backport.md`, and cite contract v1.12. Change
   `contractReconciledMinor` only as "Verify before recording a new minor"
   says (C3.10).
