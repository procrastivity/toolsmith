# ADR-0019: GitLab is a second forge for the release kit

**Status**: accepted

**Date**: 2026-12-09

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T42. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

GitLab is a second forge for the release kit, with a CONTRACT.md v1.8 amendment (*gitlab-forge step-01*). `toolsmith new --forge github|gitlab` (default `github`) picks the forge, and `check` audits each forge whose files exist. The GitHub output does not change. The skeleton gets whole-file GitLab overlays: `.gitlab-ci.yml` (verify and build stages, tag-only `upload` and `release` jobs, one `unstable` job behind `TOOLNAME_UNSTABLE=1`), `scripts/install.sh`, `contrib/release` and `contrib/publish-unstable`, all derived from a private GitLab-hosted tool (the source tool), with the private tool that it ported its pipeline from (the origin tool) as the check. C1.1: "CI" means `.github/workflows/ci.yml` or `.gitlab-ci.yml`. C6.4: the release pipeline is `release.yml` or the release-tag jobs in `.gitlab-ci.yml`; on GitHub CI generates the notes, and on GitLab they come from the annotated tag (the `release` job reads `CI_COMMIT_TAG_MESSAGE`, written by `contrib/release` with `make release-notes`; a GitLab tag pushed by hand gets its own message as the body, the skeleton's job falls back to `Release <tag>` when the message is empty (the source tool's own fallback never fires, so the skeleton fixes it), and the source tool records that git-cliff never runs in CI, which is the only reason on record). C6.5: on GitLab, `.gitlab-ci.yml` holds CI and the release pipeline, so "CI never publishes" means the publish-job rule. Verify jobs run through `nix develop … --command` (a `--profile <path>` between them is allowed, **[check]**), no publish job runs outside a release-tag pipeline (read, not checked; the `unstable` job is the exception, as `unstable.yml` is under T41), and every `image:` is pinned by `@sha256:` digest (**[check]**). C6.2 gains two changes. It accepts the source tool's stricter pair `--match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*'` beside `--match 'v[0-9]*'` (parity divergence D11, with Stage 6). When the repo has `bin-v*` tags, `tag_pattern` must be the anchored `^v[0-9]+\.[0-9]+\.[0-9]+$`: the unanchored `v[0-9]*` matched `bin-v` tags and made seven consecutive release bodies of the origin tool span every earlier release (fixed in that tool). This reverses parity divergence D9 in part; with no `bin-v*` tags the D9 tolerance stays. Forge detection (D4) is parity divergence D10. The amendment is additive (T20): existing tools conform with no change, except a tool that carries that release-notes bug, and `contractReconciledMinor` is untouched (T38). `promote-stable` is unchanged; it already detects both forges (T39). Not in scope: dual-forge publishing or mirror fan-out (a decision of the source tool). Design record: `engineering/implementation/gitlab-forge-decisions.md`.

---

## Notes

Rejected: detecting the forge from the module host (the `custom-module` golden uses `example.com/x/acme`, which names no forge); one script per tool that sources a forge library (every GitHub script changes shape, so every existing tool gets churn); a separate GitLab contract clause set (the existing clauses already say what is needed once "CI" and "release pipeline" name both forges).

- The design record is [gitlab-forge decisions](../implementation/gitlab-forge-decisions.md).
- The release kit that the decision changes is in [The release kit](../specs/release-kit.md).

## Amendments
