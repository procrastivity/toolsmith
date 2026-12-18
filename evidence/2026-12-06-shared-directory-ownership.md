# Shared-directory ownership — generated shared-file ownership and recovery

Date: 2026-12-06. Repository: procrastivity/toolsmith. Fetched origin/main,
initial HEAD and implementation base were all
`b10907811bda9161998df88617b5df6a3236f796`, not assumed from the assessment.
This record describes the uncommitted candidate submitted for independent
review. Exact patch/source hashes accompany that submission rather than
embedding a self-referential candidate hash in this source file.

Environment: Linux amd64 orb; pinned `nix develop`, Go 1.24.10,
golangci-lint 2.1.6. No account/native service/search calls or real user
installs. All executable ownership scenarios use disposable HOME,
XDG_CONFIG_HOME, XDG_DATA_HOME and XDG_STATE_HOME roots.

## Reproduce

From the candidate root:

```sh
nix develop --command make check
nix develop --command go test ./internal/verbs/new -run 'TestGenerated(SharedOwnership|Ownership)' -count=1 -v
nix develop --command go test -race ./...
nix develop --command make cross-compile
nix build --no-link --print-out-paths
git diff --check
```

New candidate files must be tracked or intent-to-add before a Git-backed
Nix flake can see them. This run used intent-to-add, not an implementation
commit. Do not run a package build that silently excludes those files.

## Observed results

| Check | Decisive result |
| --- | --- |
| `make check` | Exit 0; shellcheck passed, golangci-lint `0 issues.`; all Go packages passed; freshly generated smoke app lint/build/vet/test passed. |
| Explicit generated ownership suite | Exit 0; all seven top-level tests below passed, including every recovery boundary subcase and both round-1 regressions. |
| `go test -race ./...` | Exit 0; all packages passed, including generated-executable test orchestration. |
| `make cross-compile` | Exit 0; static Linux amd64 and Darwin arm64 binaries built. Darwin was not executed. |
| `nix build --no-link --print-out-paths` | Exit 0; actual package built with the new runtime and embedded/generated support included. |
| `git diff --check` | Exit 0; no whitespace errors. |

The real executable tests are in
`internal/verbs/new/ownership_e2e_test.go`. They generate and build apps
from the candidate, not mocks of lifecycle helpers. Only the test fixtures
register a generic `shared` target: a complete config.d fragment plus an
exclusive nested skill tree. No product-specific target was added.

| Executed test | Assertions that distinguish unsafe implementations |
| --- | --- |
| `TestGeneratedSharedOwnership` | Two independently named apps in a populated shared root; unrelated dangling symlink ignored; neighbor edits/removal do not cause drift; neighbor bytes preserved by install/upgrade/uninstall; identical foreign bytes conflict; current/forced-current and genuinely rebuilt version-only executable leave bytes and mtimes unchanged; missing/current/stale/modified/unowned-conflict states, multiple component findings and named comparisons; bounded force and unchanged drift-refusing uninstall. |
| `TestGeneratedOwnershipBoundaries` | Traversal, absolute/out-of-scope outputs, overlapping destinations and duplicate IDs refuse before output; destination/ancestor/receipt symlinks refuse; multiple path faults plus unrelated component drift remain visible; malformed/foreign/unsupported/root-rebound/out-of-scope/kind-changed receipts cannot authorize mutation; HOME fallback receipt mode is 0600. |
| `TestGeneratedOwnershipRetirement` | Supported rename writes new content and removes old name; edited retired name refuses before writing new name unless install-force explicitly requested; empty file component retires its old member; uninstall identifies obsolete names from the receipt without rendering. |
| `TestGeneratedOwnershipRecovery` | Errors and process exits after durable pending/first writes/member changes/receipt commit/cleanup; uninstall failures after member removal and receipt removal; eight mixed rename boundaries tested with errors and crashes; doctor diagnoses pending work; ordinary force cannot bypass it; explicit same-verb/content recovery succeeds; wrong verb/output, intervening edits and forged pending paths refuse; completed receipt recovery preserves receipt bytes/mtime. |
| `TestGeneratedOwnershipRecoveryRequiresPending` | Without pending evidence, missing/stale install with or without force and healthy-install uninstall refuse before mutation. Already-current install/recover remains no-write. Healthy files, receipt bytes and mtime remain unchanged; no fresh operation record is created. |
| `TestGeneratedOwnershipPartialReceipt` | Invalid fragment root/scope/kind or missing/duplicate/unknown identity still exposes independently valid tree drift. Malformed/type-invalid/wrong-owner/unsupported global evidence exposes both compiled components as incompatible with comparison unavailable. All invalid cases still refuse install-force/uninstall without changing edited tree bytes or receipt. |
| `TestGeneratedOwnershipConcurrency` | A process held after durable pending creation excludes same-target install/uninstall with `refusal.target-busy`; another app sharing the root installs successfully; an arbitrary concurrent external edit is not overwritten or receipted; explicit recovery refuses it until manually reconciled, then completes. |

Fault injection instruments copies of generated `operation.go` at unique
real durable boundaries. Test-only `fault.go.txt` returns errors, exits
without defers, or holds a process gate. No production fault environment
switches were added. The instrumentation asserts each source boundary is
unique, so drift cannot silently skip the intended mutation boundary.

## Round-1 regression proof

Before changing runtime or skeleton code, the following command exercised
the two added public-executable regression tests against candidate v1:

```sh
nix develop --command go test ./internal/verbs/new -run 'TestGeneratedOwnership(RecoveryRequiresPending|PartialReceipt)$' -count=1 -v
```

Exit 1: all six no-pending recovery cases wrongly returned exit 0; missing
and stale installs reported `installed`, and healthy uninstall removed its
installation. All ten partial-receipt cases reported aggregate incompatible
but omitted every component, hiding the independent edited tree.

After the engine guard and per-component validation repair, the identical
command exited 0: six no-pending cases and ten partial-receipt cases passed.
The complete generated suite, full `make check`, all-package race tests,
cross-build, package build and standalone generated race lifecycle were
rerun successfully. The replacement review bundle retains raw before/after
logs plus the exact v1 and replacement patches, so the reviewer can apply
either source to the same base and repeat the observations. Review clearance
has not been inferred from these local passes.

## Additional race-instrumented generated lifecycle

The regular race command instruments the Go test processes, not their
statically built child executables. An attempted `GOFLAGS=-race` test run
correctly failed because the existing TestMain deliberately builds
Toolsmith with CGO disabled. This was not hidden or fixed by weakening
that static-build test.

A separate generated `raceapp` was instead built with
`CGO_ENABLED=1 go build -race` using the same mixed-target fixture. Its
actual executable install/doctor/current reinstall/content upgrade/uninstall
all succeeded, no race diagnostic appeared, the neighbor stayed byte-identical,
and the owned fragment was removed. Final output:
`Generated race-instrumented mixed lifecycle passed`.
The reproducing script and full logs accompany the review bundle. This
does not claim a cross-process data-race detector; process contention is
proved by the deterministic executable concurrency test above.

## Reconciliation and delivery limits

See `engineering/implementation/shared-directory-ownership-decisions.md` for C4/T40 dispositions.
The mechanical checker does not audit ownership/deletion/recovery and its
audited list is unchanged. The preexisting reconciliation-minor 2 is not
advanced by a scoped pass of this Matter; the captured v1.6 corpus remains frozen
and now correctly reports stale against v1.7. Existing tree-only lifecycle
tests passed unchanged, including their historical stamp behavior.

This proves observed ordinary local-filesystem behavior, not adversarial
symlink-swap resistance, physical power-loss behavior, cross-root atomicity
or a particular consuming loader's tolerance of overlapping renamed files.
Linux was executed; Darwin was cross-built only. No release, deployment,
fleet migration or consumer implementation occurred. The candidate
remains local, uncommitted and unpushed pending the parent's independent
review and explicit integration instructions.
