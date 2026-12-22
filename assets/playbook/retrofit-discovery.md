# Retrofit an app's discovery entry

Preserve accepted entry points and safety rules while making one task easier to reach. Use `toolsmith doc playbook/author-discovery.md` for the entry-mode decision and exact grouped naming; this checklist does not mandate a Wip-style migration.

## Trace one task before thinning its guidance

- [ ] Inventory automatic/explicit entries, pointers, hooks and owned files. Inspect the generator and registry, not only checked-in `SKILL.md` files. Record harness/version, installation scope and which referenced guides actually ship.
- [ ] Name a positive request and a nearby non-match. Choose automatic, explicit, both or no skill. Prefer one coherent router before adding competing task-specific descriptions.
- [ ] Trace the first read to a real command. For new grouped designs, distinguish `<tool> plumbing toolsmith shape <shape>` (deterministic input document) from `<tool> plumbing toolsmith asset flows/<shape>.md` (instructions). Keep domain operations outside the reserved group. Implement a reader before guidance calls it; no placeholder shape group is needed for asset-only access.
- [ ] Route by deliverable and project state to one initial guide, allowing later dependencies. Resolve ambiguity through read-only context or a targeted question, not a state-writing probe. Deliver approval/write policy before the action; loading does not grant authority or add a blanket approval gate.
- [ ] Identify empty, ordinary and mutating branches. Record initialization/refresh effects and preserve existing approval/provenance boundaries. Separate policy changes from delivery changes.
- [ ] Thin duplication at its source only after help/detail and policy entry points work. Preserve override semantics, manifest truth, stamps, drift detection and surgical uninstall. Record which installed snapshots require upgrade and reprojection.

C4/C5 ownership and C8 shape obligations still apply. C8.6 requires grouping for a first shape or a domain/shape collision; valid flat layouts remain supported. Moving layouts preserves hidden deprecated aliases for at least one release unless a domain verb takes the spelling. Replacing a required shape skill with a pointer needs an ADR and contract amendment. Read `toolsmith doc playbook/reconcile.md` for clause-by-clause review: a clean checker result is not semantic conformance.

## Use app examples at their actual evidence level

**LDS:** [PR #63](https://github.com/procrastivity/lds/pull/63) is merged. It changes the description and judgment router of one generated Claude Code skill, retaining the table and shared guidance. Broad setup enters `lds asset guide/setup.md`; configured named-page/reorganization tasks enter create/shape; check-only work uses `lds check`. Setup can later load create/shape, and shape needs create's layer/ADR rules. Preserve setup approval, the user's manifest commit before extraction, separate extraction/reshape commits and checks before source-deleting close. Survey/scan write state and are not ambiguity probes. Normal requested page creation gains no blanket confirmation. Projection checks passed; harness-selection improvement remains unmeasured. LDS's domain `shape` is not C8, and drift/refine/accuracy have no shipped guides.

**Clast:** its separate brief/wake/retro shape entries, live flows and capture hook offer a contrasting design. Brief's empty-input stop avoids unnecessary synthesis loading. Reuse the branch principle rather than copying the skill count or assuming a hook replaces intent discovery.

**Wip:** [PR #123](https://github.com/procrastivity/wip/pull/123) is merged. It adds `wip plumbing toolsmith asset agent-write-guidance.md` and `wip plumbing toolsmith asset agent-tracker-setup-guidance.md`, ordinary/setup separation and approved inspection/cadence policy across six native adapters. Native skills still embed ordinary policy and retain tables. Nonmutating inspection skips refresh/Dispatch; isolated findings do not authorize start/select/finish. Refresh still writes and may auto-select, and existing outbox/current-turn approval and provenance remain. CLI mutation and idempotency semantics did not change. No pointer installation, discovery-default switch or new write-loading evaluation is included.

The Wip implementation's reported `make check`, actual Nix package build and packaged-binary checks establish exact policy bytes/provenance and reads without files/store, not model compliance. Earlier nine isolated sessions support bounded reads across a table-free skill and two pointers; pointer arms had no Wip skill. Earlier table-thinning reductions measured bytes, not tokens/billing. Replay appended duplicates in both variants. Pointer-only writes, compaction compliance, cross-harness selection and general retry safety remain unestablished. Keep CLI/package, agent loading/compliance and registration rollout as separate gates. Neither merged PR establishes a release or updated user installations.

**Toolsmith:** its author skill differs from new-app TODO skill assets. Help and `toolsmith doc` already expose mechanics. A short author router can direct bootstrap, intake/migrate, reconcile and new-harness work without new C8 shapes. Ordinary target-domain work stays outside that trigger. Use the affected binary's `doctor`, preserve binary-owned `CONTRACT.md`, and keep target backports/feedback target-owned. Source/design inspection is not measured discovery behavior.

## Put future defaults where authors inherit them

These playbooks teach the decision now. Separate implementation work can carry it into generated projects:

1. Add the entry-mode decision to `internal/verbs/new/new.go`'s printed checklist.
2. Update `assets/_skeleton/README.md` and its skill-asset TODOs to request a positive task, near miss, first real read, guide dependencies, write boundaries and upgrade/reprojection expectations.
3. Treat grouped runtime scaffolding as a separate proposal. Before promising `<tool> plumbing toolsmith asset <name>`, verify byte/provenance, override, no-state and lifecycle behavior. Scaffold shape documents only when shapes exist.
4. Consider thinner starter output only after those entry points work. Update Toolsmith's own author router/renderer separately; changing it does not update target-owned starter assets. Do not infer universal table removal or lazy native-policy loading from Wip's bounded evidence.

Toolsmith currently seeds TODO guidance and a generated verb table, not an entry-mode decision or grouped runtime tree. A table inventories commands but does not substitute for a deliberate workflow entry. Loader/lifecycle correctness does not establish intent selection or safe execution. These recommendations do not change the contract, the starter or Toolsmith's own skill.

**Smallest useful validation:** have an app author walk “set up docs for this project” through the author guide, recording invocation mode, first command, deferred material and first write/approval boundary. Use a nearby unrelated-code request as the non-match; compare clast only where it exposes a different branch. Review that paper walkthrough before proposing agent evaluations or fleet-wide defaults.
