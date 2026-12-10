# Evidence — GitLab forge dogfood on a self-hosted instance

**Date:** 2026-12-10. **Toolsmith:** branch `gitlab-forge` at `62e9a6c`
(Stages 1-7). **Instance:** `gitlab.xes-mad.com`, GitLab 19.5.3-ee, shared
Linux runners with the Docker executor. **Project:**
<https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood> (id 3021, public,
personal namespace), rendered by
`toolsmith new tsforge-dogfood --forge gitlab --module gitlab.xes-mad.com/bsimensen/tsforge-dogfood --no-git`.
No other project was touched. Nothing was deleted on GitLab.

## What ran

1. `make build`, then `new` as above (the printed checklist items a-h
   matched the playbook). `git init -b main`, `origin` added first, commit.
   The first commit failed with "Author identity unknown"; `git id work`,
   then the commit worked.
2. Project created through the API (`namespace_id=2372`,
   `visibility=public`). CI/CD, Releases and Package registry were on.
3. Setup in the playbook order:
   - protected branches `unstable` and `stable` (push Maintainers, merge no
     one, no force push); protected tags `v*` and `bin-v*` (create
     Maintainers);
   - `main` was NOT protected on the empty project. It became protected
     (push and merge Maintainers) when the first push created it;
   - `ci_pipeline_variables_minimum_override_role` was `developer`, so it
     was left alone;
   - project access token id 1468, name `tsforge-dogfood-unstable`, role
     Maintainer, scopes `write_repository` and `api`, expires 2026-12-17.
     Saved only as the CI/CD variable `TSFORGE_DOGFOOD_UNSTABLE_TOKEN`
     (masked, protected, raw). The value was never printed or written to a
     file;
   - pipeline schedule id 388 on `main` (`0 6 * * *`), created with
     `active: false`, variable `TSFORGE_DOGFOOD_UNSTABLE=1`. It was never
     activated.
4. Pushes, release, unstable, installs (below).

## Pipelines

| Pipeline | Ref | Result | Notes |
| --- | --- | --- | --- |
| [995885](https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood/-/pipelines/995885) | `main` | failed | `check` failed (defect 1); build jobs skipped |
| [995891](https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood/-/pipelines/995891) | `main` | failed | `check` and `cross-compile` passed; `nix-build` failed (defect 2) |
| [995897](https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood/-/pipelines/995897) | `main` | success | `check` 150 s, `nix-build` 71 s, `cross-compile` 34 s |
| [995901](https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood/-/pipelines/995901) | tag `v0.0.0` | success | `check`, `nix-build`, `cross-compile`, `upload`, `release` all passed |
| [995906](https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood/-/pipelines/995906) | `main`, source `api` | success | only the `unstable` job ([5748556](https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood/-/jobs/5748556), 117 s) |

`contrib/release v0.0.0` ran the local gate (pre-commit, `make check`,
`make race`), tagged, pushed the branch and the tag, printed the pipeline
and release URLs, then ran `contrib/promote-stable --wait 1800`. It polled
the release downloads for about 5.5 minutes, until the tag pipeline had
uploaded the assets, then created `stable` and `bin-v0.0.0` and exited 0.
It does not wait for or report the tag pipeline itself.

Release page: <https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood/-/releases/v0.0.0>.
Assets, each at `.../-/releases/v0.0.0/downloads/<name>`:
`tsforge-dogfood-linux-amd64`, `tsforge-dogfood-darwin-arm64`,
`tsforge-dogfood-install.sh`, `SHA256SUMS`. The package registry holds
`tsforge-dogfood` `v0.0.0`.

The unstable run did not need a new commit: with no `unstable` branch the
gate says "No unstable branch yet; this build creates it". `contrib/release
--unstable` (`glab ci run -b main --variables TSFORGE_DOGFOOD_UNSTABLE:1`)
started pipeline 995906. The job uploaded the package
`tsforge-dogfood-unstable` version `unstable-202612101421-cbb1d52`, checked
the assets against `SHA256SUMS`, pushed `unstable` (new branch, `812eb04`)
and printed "unstable now installs tsforge-dogfood v0.0.0 (812eb04)". The
prune had nothing to remove (one build, keep 10) and printed nothing.

## Installs (scratch locations, no token, no cookies, `env -i`, scratch HOME)

| Install | Result |
| --- | --- |
| `curl -fsSL .../-/releases/permalink/latest/downloads/tsforge-dogfood-install.sh \| sh` with `TSFORGE_DOGFOOD_INSTALL_DIR` under the scratchpad | downloaded, `SHA256SUMS` check `OK`; binary `version`: `tsforge-dogfood version v0.0.0 (commit cbb1d52, built 2026-12-10T14:18:39Z)` |
| `nix run 'git+https://gitlab.xes-mad.com/bsimensen/tsforge-dogfood?ref=stable' -- version` | `v0.0.0 (commit cbb1d52, built 2026-12-10T14:18:39Z)` |
| `nix run '...?ref=refs/tags/bin-v0.0.0' -- version` | same output as `stable` |
| `nix run '...?ref=unstable' -- version` | `v0.0.0 (commit cbb1d52, built 2026-12-10T14:22:02Z)` |

`bin/toolsmith check` on the checkout reported one finding:
`C3.10: manifest --json reconciliation is stale at v1.2; current minor is v1.8`.
It is a skeleton-wide reconciliation note, not a GitLab problem. It is not
fixed here.

## Defects and fixes

1. **Skeleton tests failed inside a GitLab job** (pipeline 995885, `check`).
   - `scripts/publish_unstable_test.go` (GitLab overlay): the test
     environment kept the job's real `CI_SERVER_FQDN` and
     `CI_PROJECT_PATH`, which the script prefers over the fixture's
     values. Three tests (PublishesAndPrunes, PrunesAcrossPages,
     LostReplyKeepsTheUpload) pushed to
     `https://gitlab.xes-mad.com/grp/sub/...` with the fixture's fake token
     ("Authentication failed") instead of the local bare repository. Two
     dry-run tests (DryRun, DryRunOriginPort) wrote the real project path
     into the README. Fix: `gitTestEnv` also drops `CI_*` and `GITLAB_CI`.
   - `internal/asset/asset_unix_test.go` (all skeletons and toolsmith): as
     root, the test drops to uid 65534 and runs a binary under the Go temp
     directory. The job's `/tmp/nix-shell.*` directory is mode 0700, so
     `fork/exec` returned "permission denied". Fix: a new `allowTraversal`
     helper adds search permission on the private parents, and restores it
     on cleanup.
   - Verified by running the rendered skeleton's `./scripts` and
     `./internal/asset` tests with `CI_SERVER_FQDN`, `GITLAB_CI` and
     `CI_PROJECT_PATH` exported, and by pipeline 995891 (`check` passed).
     The root case itself was proved only by that pipeline.
   - Toolsmith commit `c32232b`; dogfood commit `5f48d9e`.
   - The GitHub overlay and toolsmith's own `gitTestEnv` had the same
     exposure (`GITHUB_REPOSITORY` in Actions). They now also drop
     `GITHUB_*`, `GH_TOKEN`, `CI` and `RUNNER_*` (review fix, same commit
     as the other review fixes).
2. **`nix-build` failed with "inconsistent vendoring"** (pipeline 995891).
   `new` does not write `vendor/`, and the flake has `vendorHash = null`.
   The checklist item 3 says to run `go mod vendor`, but the GitLab setup
   (step b) said to push `main` without it. No code change: the playbook now
   says so (below). Dogfood commit `cbb1d52` (`go mod vendor`).

The release, promote-stable, upload and unstable scripts needed no change:
they ran unchanged.

## Doc problems found

All in `toolsmith doc playbook/release-and-hygiene.md`. Fixed in toolsmith
commit `861ce00` unless marked open.

- Step b did not mention `go mod vendor` (defect 2).
- Step d said a new project protects `main` by default. An empty project
  has no protected branch until the first push creates `main`.
- Step e said a self-managed instance defaults to Maintainer. This instance
  defaults to Developer.
- Fixed in `97075c9`: the checklist printed by `new` (items b and d, both
  goldens) now says to commit `vendor/` and that `main` is protected when
  the first push creates it.
- Open: `glab api ... -f 'scopes[]=api' -f 'scopes[]=write_repository'`
  returned a bare HTTP 400 for the token request. A JSON body with
  `--input -` worked. The docs do not say how to create the token; the
  settings page is the documented route.
- Open: `contrib/release` prints no result for the tag pipeline, and the
  promote-stable wait gives no hint that it is waiting on that pipeline.
  About 5.5 minutes of "not downloadable yet" lines looked like a hang.
- Fixed in `97075c9`: the git identity for the first commit is now named in
  step b of the playbook and in checklist item b.

## Left in place

Project, token 1468 (expires 2026-12-17), the CI/CD variable, the inactive
schedule 388, the `stable` and `unstable` branches, the `v0.0.0` and
`bin-v0.0.0` tags and the package versions remain on GitLab. The scratch
checkout is at
`/tmp/claude-1000/s/672130624368/scratchpad/s8/tsforge-dogfood`.
