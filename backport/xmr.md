# Back-port punch list — `xmr`

What `xmr` (`gitlab.xes-mad.com/bsimensen/xmr`, branch `main`) would adopt
from the toolsmith skeleton's GitLab release kit, now that the kit exists
as `toolsmith new --forge gitlab`.

xmr is the origin of the GitLab pipeline: xy ported it, and the skeleton's
GitLab kit follows xy's later changes. So this list holds what xy and the
skeleton added after xmr, plus one fixed defect and some history.

Audited 2026-12-09 at xmr `805c911` (the merge of MR !19). The audit read
the files in `~/Code/xmr`, and `toolsmith check ~/Code/xmr` reports one
finding: C3.10 (item 10). xmr's earlier C6.5 findings, which its decision
D14 accepted as an exception, are gone: toolsmith contract v1.8 lets
`.gitlab-ci.yml` hold CI and the release pipeline. D14 can be retired.

This Matter writes notes only. No file in xmr changed. Each item names the
skeleton file to read, so a session in xmr can pick one up alone. The paths
`assets/_forge/gitlab/...` and `assets/_skeleton/...` are in toolsmith.

---

## Known history, not work to do

**The release bodies of v0.1.1 to v0.1.7 are cumulative.**
xmr's `cliff.toml` had the legacy unanchored `tag_pattern = "v[0-9]*"`.
It is a regex, so it also matched the `bin-vX.Y.Z` tags that
`promote-stable` creates. Every release body from v0.1.1 to v0.1.7
spans every earlier release: the tag message of v0.1.N holds N+1 release
sections (v0.1.1 has 2, v0.1.7 has 8). v0.1.0 is clean only because
`bin-v0.1.0` came later. The GitLab release body is the tag message, so the
published releases show the cumulative text.

The fix is xmr commit `9875f59` (branch `fix/cliff-tag-pattern-anchor`),
merged by MR !19 as `805c911`. `cliff.toml` now has
`tag_pattern = "^v[0-9]+\\.[0-9]+\\.[0-9]+$"`. v0.1.8 is the first release
made with it, and its tag message has one release section. xmr records the
fix as its decision D28.

The owner decided not to repair the published bodies of v0.1.1 to v0.1.7.
They stay as they are. Nothing in xmr or toolsmith asks anyone to edit
them. `toolsmith check` now reports an unanchored `tag_pattern` under C6.2
when a repo has `bin-v*` tags, so the same defect cannot return unseen.

---

## `contrib/release`

Source: `assets/_forge/gitlab/contrib/release`. xmr's copy is the original
port, older than xy's.

**1. The first release is not explicit.**
xmr takes `CURRENT` from `git describe` and falls back to `0.0.0` when
there is none (lines 78-85). So `contrib/release --patch` on a repo with no
release tag silently cuts `v0.0.1`, and `--major` cuts `v1.0.0`. The
skeleton refuses and says `cut the first one explicitly: contrib/release
v0.0.0` (lines 173-191), and its `usage` says the same. The explicit
`vX.Y.Z` form still works. xmr has released v0.1.8, so this matters only
for a new project. Low priority for xmr.

**2. The strict `git describe` pair.**
xmr's Makefile (line 7) and `contrib/release` (line 78) use
`--match 'v[0-9]*'`, and the Makefile adds `--always`. The glob does not
match `bin-v*` tags (a glob matches the whole name), but it would match an
rc tag such as `v0.2.0-rc1`. xmr has none. The skeleton uses
`--match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*'` and no `--always`
in the Makefile, `contrib/release` and `contrib/publish-unstable`.
`toolsmith check` accepts both forms (toolsmith `docs/binary/parity-divergences.md`, D11), so xmr reports nothing here.
The change has one visible effect: a build from an untagged repo stamps
`dev`, not a bare sha. Optional.

**3. The release gate and the push are the older design.**
xmr's script runs `make check` only, has no fast-forward check, and does not
delete the local tag when a push fails. The skeleton has all three
(`pre-commit run --all-files`, `make check`, `make race`; the check at
lines 213-238; `undo_tag` at line 264), and `DIST`, `web_url`, and the
unreachable-tag and malformed-tag messages. xy's backport note, items 1 to
6, describes each one with the same pointers (`backport/xy.md`). Read
that note, and apply it to xmr's script. `make race` needs a `race` target:
xmr's Makefile has none.

---

## `.gitlab-ci.yml`

Source: `assets/_forge/gitlab/.gitlab-ci.yml`.

**4. `workflow: rules` start a pipeline for every tag.**
xmr's `workflow: rules` (lines 14-20) start a pipeline when `$CI_COMMIT_TAG`
is set, with no pattern. Its `upload` (line 94) and `release` (line 110)
jobs use the same bare `if: '$CI_COMMIT_TAG'`. So any tag on a commit that
has `.gitlab-ci.yml` runs the publish jobs: `v0.2.0-rc1` would upload and
create a release. A `bin-vX.Y.Z` tag starts no pipeline today only because
the stable tree has no `.gitlab-ci.yml`.

Under the contract's publish-job rule (C6.5, read and not checked),
no publish job runs outside a release-tag pipeline. xmr does not plainly
meet that rule, and `toolsmith check` does not see it, so the audit passes.
xy and the skeleton use this shape:

```
workflow:
  rules:
    - if: '$CI_PIPELINE_SOURCE == "merge_request_event"'
    - if: '$CI_COMMIT_TAG =~ /^v\d+\.\d+\.\d+$/'
    - if: '$CI_COMMIT_TAG'
      when: never
    - if: '$CI_COMMIT_BRANCH && $CI_OPEN_MERGE_REQUESTS'
      when: never
    - if: '$CI_COMMIT_BRANCH'
```

with `$CI_COMMIT_TAG =~ /^v\d+\.\d+\.\d+$/` on `upload` and `release` as
well (skeleton lines 25-33, 128 and 144). Do this one first.

**5. The `release` job's fallback never fires.**
xmr (lines 114-115) has the same two lines as xy: `printf '%s\n'` writes
a newline, so `test -s` is always true, and a hand-pushed tag with an
empty message gets a one-newline body. The skeleton (line 150) tests the
variable: `if [ -n "$CI_COMMIT_TAG_MESSAGE" ]; then …; else echo "Release
$CI_COMMIT_TAG"; fi > RELEASE_NOTES.md`. Only a hand-pushed tag has an empty
message, because `contrib/release` writes the notes.

**6. The gate is `lint` plus `test`.**
xmr's jobs run `make lint` and `make test`. It has no `make race` and no
`pre-commit run`. The skeleton runs `pre-commit run --all-files`,
`make check` and `make race` in one `check` job. Add `make race` only if
xmr wants the race detector in CI. It needs a `race` target in the
Makefile, with `CGO_ENABLED=1` set in the target: the pipeline sets
`CGO_ENABLED: "0"` for every job.

**7. No `interruptible`, no `timeout`, no pre-commit cache.**
The skeleton marks the verify and build jobs `interruptible: true`, sets
`timeout: 60m` on `unstable`, and caches `.pre-commit-cache/` through
`PRE_COMMIT_HOME` (lines 45, 66-67). The first needs the project's
auto-cancel setting. The pre-commit cache helps only when xmr's CI runs
pre-commit, which item 6 would add.

**8. What xmr already has.**
The Nix-store cache (`.nix-cache/` keyed on `flake.lock`) and the Go cache
(`.go-mod-cache/` keyed on `go.sum`) are xmr's own design, at lines 44-48.
xy copied them, and the skeleton keeps them. There is nothing to adopt.

---

## The unstable track

**9. xmr has no unstable track.**
It has no `contrib/publish-unstable`, no `contrib/lib/binary-flake.sh`, no
`unstable` job, and no `XMR_UNSTABLE*` variables. The skeleton's GitLab
kit has all of them. Add the track only if xmr's users want prebuilt
builds of `main` between releases. To add it:

- start from `assets/_forge/gitlab/contrib/publish-unstable`, and replace
  `TOOLNAME` with `XMR`;
- adopt the shared library, `assets/_skeleton/contrib/lib/binary-flake.sh`,
  and `assets/_skeleton/contrib/binary-flake.nix.in`. xmr's stable kit is
  the older one: it has `contrib/stable-flake.nix.in` and no library. The
  playbook lists this under "Auditing an existing tool's release kit"
  (`toolsmith doc playbook/release-and-hygiene.md`);
- add the `unstable` job and the `$XMR_UNSTABLE == "1"` rule on `.nix`
  (skeleton lines 70-72 and 182-198);
- add the tests, `assets/_forge/gitlab/scripts/publish_unstable_test.go`;
- do the project setup in "One-time GitLab setup" in the same playbook
  page: the token `XMR_UNSTABLE_TOKEN`, the protected `unstable` branch,
  the schedule, and the pipeline-variable role.

---

## Contract

**10. C3.10: manifest reconciliation is stale at v1.6.**
`toolsmith check` says: "C3.10: manifest --json reconciliation is stale at
v1.6; current minor is v1.8". The later additions are v1.7 (C4.2, C4.4,
C4.6 to C4.9, T40) and v1.8 (C1.1, C6.2, C6.4, C6.5, T42). This is xmr's
own work, not a skeleton change: read both history rows and run
`toolsmith doc playbook/reconcile.md`. Then raise the recorded minor in
the manifest. The v1.8 changes need no file change in xmr, except the
anchored `tag_pattern`, which xmr has. Item 4 is the one v1.8-adjacent
change worth making.
