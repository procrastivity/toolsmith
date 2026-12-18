# Shared-directory ownership — decisions

The external design of record is the Beau-approved Toolsmith assessment,
revision 4, sections 1–12:
https://ampcode.com/artifacts/ky-tavily-toolsmith-assessment-a06d0038-4a00-49db-ab2c-125e732de771.
Linear BDS-295 covers generic implementation stages 1–4. The existing WIP
Toolsmith binding holds matter `shared-directory-ownership`
(`01M94J2ZRVC6EQHVAC39CQK9BP`). This file records implementation choices;
it does not replace the approved ownership/recovery policies.

**Status: locally implemented against fetched origin/main
`b10907811bda9161998df88617b5df6a3236f796`; awaiting independent review.**
No commit, push, release, consumer migration or default-branch change is
authorized by this record.

## Boundaries and choices

- C4.2/T40: optional `Harness.Plan` selects component support. Legacy
  registry rows, whole-tree stamps, `Status` and example target remain
  unchanged. The runtime and generated skeleton carry the same support;
  drift gates enforce their correspondence.
- C4.4/T40: `plan.go` validates compiled scopes/bindings; `receipt.go`
  inspects files and persists private receipts; `operation.go` performs
  locked, recoverable mutation. This is separate from public command
  manifests and legacy stamps, not a new package manager or global registry.
- C4.3: install/uninstall verbs choose refusal and force policy. Targets
  supply roots/content with `Plan(&manifest)`; `Plan(nil)` supplies the same
  scope without rendering, so uninstall can use obsolete receipted names.
- C4.6: aggregate precedence does not discard component findings. Files
  inspect desired/receipted members only; exclusive trees still inspect
  unexpected members. Files outside a compiled file scope never become
  deletion authority merely by appearing in a receipt or pending record.
- C4.8: recovery is an explicit `--recover` on a named target, with the
  recorded verb and identical content. Pending old/new receipts and member
  hashes precede mutations; receipt commit follows verified completion.
  Atomic replacement and directory/file sync are used, but multiple roots
  are not a filesystem transaction. Names are added before retirement;
  loader-specific overlap safety is not established by generic tests.
- Same-target serialization uses nonblocking `flock` on a persistent
  private regular file. Never unlink the lock inode: a second inode would
  permit two holders. Kernel release handles process crashes. This does
  not lock arbitrary writers; snapshots are rechecked before mutation and
  receipt commit. Symlink checks are not an adversarial openat sandbox.
- Fault hooks exist only in copies of generated test executables at real
  durable boundaries. There are no production environment fault switches,
  quotas or accepted-capability restrictions added for tests.

## Reconciliation and limits

Contract v1.7 extends C4.2, C4.4, C4.6–C4.9 without changing clause anchors
or the public manifest schema. T40 records Beau's policy approval. Guides
cover target selection, historical scope, refusal/force and explicit
recovery. The checker explicitly excludes runtime ownership/recovery from
its mechanical audit; its audited-clause list is unchanged.

This is a scoped reconciliation of BDS-295, not a claim that every existing
Toolsmith clause has been newly reviewed. The preexisting
`contractReconciledMinor = 2` is intentionally not advanced to 7 on the
strength of this work. Version-currency tests now use v1.7 as current;
the captured v1.6 corpus remains frozen and correctly reports stale.

## Independent review round 1 repairs

The parent returned two confirmed P2 findings. Both were reproduced through
generated public executables before repair, then the same regression cases
passed after repair. This is the replacement candidate for re-review, not
independent clearance. The changes-requested count remains 1 of 5.

- `--recover` with no pending record now refuses any fresh mutation in the
  shared operation engine with `refusal.no-pending-operation`. Install of
  already-current content still returns its harmless no-write result;
  missing uninstall still reports not installed. Force cannot convert
  absent recovery evidence into permission to install, upgrade or delete.
- Receipt validation distinguishes globally unusable evidence from local
  component problems. A malformed/type-invalid/wrong-owner/unsupported
  receipt makes every compiled component incompatible, with its comparison
  explicitly unavailable. A missing/duplicate/invalidly bound component
  does not hide a separately validated sibling's drift. Inspection never
  follows invalid component paths, and any receipt problem still prohibits
  mutation of the entire target. Failed JSON decoding discards partially
  populated fields instead of accidentally trusting an apparently valid
  sibling from unusable evidence.

## Where this stands

Generic generated support and executable evidence are ready for independent
review; see `evidence/2026-12-06-shared-directory-ownership.md`. Consumer
BDS-296 remains blocked/not started until the parent clears the exact
candidate. Existing generated apps update deliberately; there is no
automatic migration, Ky/Tavily target, native service lookup or real user
installation in this matter.
