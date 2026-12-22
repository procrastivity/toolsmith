# Choose an app's discovery entry

Choose the smallest entry that connects a user's request to the right work. Keep deterministic mechanics in the CLI and load workflow detail when its branch is needed.

This is author advice, not a contract amendment or a discovery-default switch. Read this before filling a new app's skill assets; use `toolsmith doc playbook/retrofit-discovery.md` for an existing app. `toolsmith doc` lists both pages. The starter does not yet generate a grouped reader or make these entry decisions for you.

## Choose the entry by intent

For one coherent task, name a positive request, a nearby non-match, the first real command, and the first write or approval boundary. Then choose:

- **Both automatic and explicit:** recommend this when ordinary language identifies the job and users may deliberately request it. Reuse one workflow. For example, “set up docs for this project” and a deliberate docs-setup invocation can enter the same setup guide.
- **Automatic only:** a contextual helper with no useful named entry, where the harness supports that distinction. Name the context narrowly enough to exclude adjacent work.
- **Explicit only:** a workflow that should start only when requested because broad matching would interrupt unrelated work. Slash syntax alone does not disable automatic selection.
- **No skill:** a direct CLI request, script/human-only operation, or operation already reached by a suitable pointer or event. Help explains mechanics; PATH/help alone does not connect natural-language intent to an app.

These are proposed defaults. Research the actual harness/version's discovery and invocation controls; there is no new portable Toolsmith switch. Loading instructions grants no authority to write. A required C8 shape skill cannot be replaced by a pointer alone without an ADR and contract amendment.

Use a small managed **pointer** in persistent guidance when native discovery is unavailable or a demonstrated gap warrants always-loaded text. It names intent and an exact first read; a sibling file does not load itself. Use a **hook** when an event identifies an operation, as clast's capture hook does. Capture does not select a briefing. Preserve installation scope, ownership, drift detection and surgical uninstall.

## Give each layer one job

- Discovery metadata or a persistent pointer: intent, nearby exclusion and exact first entry.
- Activated skill: route by requested deliverable and project state to one initial guide. Permit later guide dependencies.
- CLI: deterministic selection, validation, state transitions, structured results and enforceable safety. Deterministic does not mean read-only.
- Live guide or flow: the selected sequence, judgment and approval boundaries, delivered before the affected actions.
- Help, prompts and references: syntax and branch-specific detail on demand.

Start with one coherent router before adding task-specific skills. Do not defer critical policy until a reader exists and can deliver it before use. Installed skill bodies capture a snapshot; a live reader and an upgraded binary do not update those bodies or whole-document overrides.

## Use exact grouped names for new designs

A **verb** is an operation exposed by the CLI; a **group** organizes commands. A **write** changes stored state or files. A **skill** is a harness entry. A **flow** documents a workflow; reading it does not execute it. A C8 **shape** is a named LLM-assisted workflow defined once in `assets/flows/<shape>.md`, with the contract's delivery forms. An ordinary guide or command is not automatically a shape.

For a new app named `docs-tool`, these are illustrative paths the author must implement:

- `docs-tool plumbing toolsmith asset flows/setup.md` reads the workflow instructions.
- `docs-tool plumbing toolsmith shape setup` returns the deterministic input document that begins that flow. Each shape document is a separate verb.
- `docs-tool plumbing <domain-verb>` performs domain operations, including writes where appropriate.

C8.6 reserves `toolsmith` directly under `plumbing`; its sanctioned members are `shape` and `asset`, not `guidance`, `doc` or `check`. Do not add an empty shape group for an asset-only reader. The grouped layout frees domain verbs to share a shape's name. C8 normally requires a CLI-side LLM verb and skill form; when porcelain already occupies the top-level name, the shape is skill-only.

Current contract requirements: use grouped layout for a first shape or a domain/shape-name collision. Valid existing flat layouts remain supported. A migration keeps hidden deprecated old spellings for at least one release, except where a domain verb takes the old spelling. Prefer grouped paths for new guidance and changes, but do not advertise commands an unchanged app lacks. Read `toolsmith doc CONTRACT.md` for C8's full obligations.

## LDS, clast and Wip need different entries

**LDS: one router, several guides.** “Set up docs for this project” enters the existing `lds asset guide/setup.md`. A named page or document reorganization enters create or shape when `.lds/config.yaml` exists; otherwise setup comes first. A check-only request goes directly to `lds check`. For ambiguous “improve docs,” inspect read-only context or ask one targeted question: survey/scan write state. Setup can later reach create/shape, and shape needs create's layer/ADR rules. Preserve setup approval, the user's manifest commit before extraction, separate extraction/reshape commits and checks before source-deleting close. Do not add blanket confirmation to requested page creation.

[Merged LDS PR #63](https://github.com/procrastivity/lds/pull/63) changes only discovery description and judgment router assets. Projection checks established valid generated text, one skill, retained shared guidance and table; they did not measure selection. LDS has no C8 flows or plumbing namespace. Its domain `shape` group is not a C8 shape. The current `lds asset` spelling is a real example, not the recommendation for new grouped designs.

**Clast: distinct shapes and an event hook.** Its brief/wake/retro entries read live flows; capture uses a hook. Brief stops on empty input before loading synthesis prompts. That branch illustrates useful deferred loading; three skills are not a default every app should inherit.

**Wip: a live policy reader, with ordinary policy still installed.** [Merged Wip PR #123](https://github.com/procrastivity/wip/pull/123) supplies these real commands:

```sh
wip plumbing toolsmith asset agent-write-guidance.md
wip plumbing toolsmith asset agent-tracker-setup-guidance.md
```

All six native adapters retain ordinary policy and command tables; tracker setup is deferred. Approved policy exempts nonmutating inspection from refresh/Dispatch and keeps isolated findings from authorizing start/select/finish. CLI mutation and idempotency semantics are unchanged. The PR adds no pointer installation or discovery-default switch. Merge alone does not establish release or updated installations.

Reported `make check` and an actual Nix package build passed; the packaged binary returned exact shipped policies/provenance without creating files/store. Earlier pointer comparisons support bounded reads, not pointer-only writes. No new write-loading evaluation establishes compaction compliance, cross-harness selection or general retry safety. Byte reductions in earlier table-thinning experiments are not token/billing savings; decision replay appended duplicates in both variants. Keep CLI/package checks, agent loading/compliance and registration rollout as separate gates.

## Toolsmith author work is separate from app work

Toolsmith's own generated author skill and the target-owned TODO skill assets written by `toolsmith new` are separate products. Neither is changed by this playbook. Help and `toolsmith doc playbook/<name>.md` already expose author mechanics without inventing a C8 workflow:

- Bootstrap: read `playbook/bootstrap.md`, then use `toolsmith new`; it writes files and normally initializes Git and commits.
- Legacy material: read `playbook/intake.md`, then `playbook/migrate.md`.
- Contract adoption: read `playbook/reconcile.md`; `toolsmith check` audits marked mechanical clauses, not semantic conformance.
- Harness support: read `playbook/new-harness-target.md`; projection diagnosis uses the affected app's `doctor`, not `toolsmith doctor` for an LDS problem.

Recommend both entry paths for those clear author intents. Clarify broad “audit” or “release” requests; use release-and-hygiene only for scoped author release work. Exact doc/check requests need no extra skill. Ordinary docs work or domain bugs do not become Toolsmith tasks because the app uses its chassis. Inspection grants no migration, install or release authority. Keep backports and gaps in the target's `.toolsmith/backport.md` and `.toolsmith/feedback.md`.

`toolsmith skeleton _skeleton/<path>` inspects raw, unsubstituted starter content. `toolsmith plumbing toolsmith asset playbook/intake.md` would be a future reader, not a current command: the first `toolsmith` is the binary and the second the reserved subgroup. Preserve binary-owned `CONTRACT.md` rather than making the audited contract overrideable.

**Smallest useful validation:** ask an app author to walk “set up docs for this project” through this page and record entry mode, first real command, deferred detail and first write/approval boundary. Compare clast only where its branch differs. This checks guide usability, not agent selection. No agent evaluation is required to read or adopt this advice.
