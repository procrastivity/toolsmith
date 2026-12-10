# Back-port punch list — `xy`

What `xy` (`gitlab.xes-mad.com/bsimensen/xy`, branch `main`) would adopt
from the toolsmith skeleton's GitLab release kit, now that the kit exists
as `toolsmith new --forge gitlab`.

xy is the source of that kit. Most of the kit is xy's own files: the
Stage 6 changes (the explicit first release, the strict `git describe`
pair, the CI caches, the `workflow: rules` that skip `bin-v*` tags) came
from xy into the skeleton, so xy has nothing to adopt for them. This list
holds only what the skeleton has and xy lacks.

Audited 2026-12-09 at xy `8add08c`, against toolsmith
`gitlab-forge` (Stage 6 merged). `toolsmith check ~/Code/xy` reports one
finding, C3.1 (`xy manifest --json` is not implemented). That finding
stays xy's own: xy takes selected conventions only and does not adopt the
CLI chassis (xy `docs/tooling.md`, first paragraph). Nothing below changes
it.

This Matter writes notes only. No file in xy changed. Each item names the
skeleton file to read, so a session in xy can pick one up alone. The paths
`assets/_forge/gitlab/...` and `assets/_skeleton/...` are in toolsmith.

Nothing here is urgent. Items 1, 2, 8 and 9 reduce the chance of a bad state after a failed
push or a wrong run, and are the ones worth doing first.

---

## `contrib/release`

Source: `assets/_forge/gitlab/contrib/release`. xy's copy is the older
port (`09be7b2`, `367e849`). Take the skeleton's script, remove the
`--keep` handling if xy does not want it, and keep xy's own two-binary
text in the `usage` and the closing message.

**1. No fast-forward check.**
xy runs the whole gate, writes the tag, and only then finds at the push
that the branch is behind or diverged. The skeleton checks first
(lines 213-238): `git ls-remote --exit-code` tells an absent branch (exit
2) from a network failure (any other code), then `git merge-base
--is-ancestor origin/<branch> HEAD` must hold. Copy that block, placed
before the gate.

**2. A failed push leaves the local tag.**
In xy, `git push` of the branch or the tag fails under `set -e`, and the
local `vX.Y.Z` stays. A rerun then stops with "tag already exists". The
skeleton's `undo_tag` (line 264) deletes the tag, says which push failed,
and says whether the branch went out. Copy `undo_tag`, the
`BRANCH_PUSHED` flag, and the two `|| { undo_tag; exit 1; }` push lines.

**3. The gate runs `make check` only.**
xy's script runs `make check` (line 156). The skeleton runs
`pre-commit run --all-files`, `make check` and `make race` (lines
240-242). For xy, `make check` is `lint test build`, and `lint` already
runs pre-commit on every tracked and unignored file, so the pre-commit
line adds little. The real gap is `make race`: xy's verify jobs and release-tag
pipeline never run it. Only the `unstable` job (`publish-unstable`, line
189) and `make upgrade-ky` (Makefile, line 36) do. Add `make race` after
`make check`. Add the pre-commit line only if you want the script to match
the skeleton.

**4. `DIST` is hard-coded.**
xy writes `dist/RELEASE_NOTES.md` in three places (lines 164, 165, 173) and its Makefile has no
`DIST`. The skeleton has `DIST ?= dist` in the Makefile and
`DIST=${DIST:-dist}` in the script (line 31), and passes `DIST` to
`make release-notes` (line 247). It is cosmetic for xy. Adopt it together
with the Makefile change or not at all.

**5. The closing URL is built from `git@host:` only.**
xy turns `git@host:path` into an https URL and strips `.git`. An `ssh://`
origin, an https origin with credentials, and a trailing slash all
produce a wrong link. The skeleton's `web_url` (lines 57-69) handles scp,
`ssh://` (the ssh port is dropped), and `http(s)` forms, and prints a
generic hint when the origin is a local path. Replace the four lines that
build `WEB_URL` with it.

**6. Two messages for tags that are out of reach.**
- xy says "no release tag exists yet; cut the first one explicitly" when
  `git describe` finds nothing. In a shallow clone, or when tags are not
  fetched, that tells the user to cut `v0.0.0` below the existing
  releases. The skeleton (lines 176-191) says "no release tag is
  reachable from HEAD" when the clone is shallow or any `vX.Y.Z` tag
  exists.
- xy's glob lets a tag with extra dot segments (`v1.2.3.4`) through, and
  the bump arithmetic then breaks. The skeleton refuses with "the latest
  release tag … is not vX.Y.Z" (line 191).

**7. `--unstable` has no `--keep N`.**
The skeleton accepts `--keep N` with `--unstable` and `--force-unstable`
(lines 78-121) and passes `--variables XY_UNSTABLE_KEEP:N`. Its usage text
names it. It also warns when local `main` is ahead of `origin/main`, and
fetches `origin/main` first. xy has the warning but not `--keep`. Optional.

---

## `contrib/publish-unstable`

Source: `assets/_forge/gitlab/contrib/publish-unstable`. Keep the Ky parts
(see "What xy keeps"). Take the rest.

**8. No rollback on a failed push.**
xy uploads the package version, then pushes `unstable`. When the push
fails, the version stays in the registry and no branch names it, until a
later prune removes it. The skeleton's `cleanup` (lines 243-261) deletes
the version this run uploaded, through the packages API with the project
token. It skips the delete when `unstable` on origin already names the new
commit (a lost reply). The version is marked before the first upload, so a
partial upload is also cleaned. A version that already exists is refused
before any upload (line 311), so the script never deletes one it did not
create. xy already has the token. Copy `pkg_ids`, `cleanup` and the
`UPLOADED` and `PUSHED` flags. xy's own `cleanup` restores `go.mod` and
`go.sum`: merge the two, and keep the restore.

**9. The branch guard passes when both variables are empty.**
xy (line 100) compares `${CI_COMMIT_BRANCH:-}` with
`${CI_DEFAULT_BRANCH:-}`, so two empty values pass. The skeleton (line
116) also requires `CI_DEFAULT_BRANCH` to be non-empty. It is a one-line
change.

**10. `CI_SERVER_HOST` drops a non-default port.**
xy builds the project path (line 244) and the push URL (line 276) from
`CI_SERVER_HOST`. The skeleton uses `CI_SERVER_FQDN` (GitLab 16.10 and
later), which keeps a port, and falls back to `CI_SERVER_HOST` (lines
146-148). xy's instance has no port, so this changes nothing today. Adopt
it when xy moves to an instance that has one.

**11. The prune reads one page.**
xy asks the packages API for `per_page=100` once. A `XY_UNSTABLE_KEEP` of
100 or more then never prunes. The skeleton reads pages until a short
page (line 383) and caps the loop at 100 pages. Low priority, because xy
keeps 10.

**12. Package version names differ.**
xy uses `<UTC yyyymmddHHMM>-<xy7>-<ky7>`. The skeleton uses
`unstable-<UTC yyyymmddHHMM>-<sha7>`. Do not change xy: the prefix exists
so the skeleton's prune and its shared `PKG` line match the GitHub copy,
and xy has no GitHub copy.

**13. The unstable test covers the gate only.**
`scripts/publish_unstable_test.go` is 190 lines and one test function,
`TestPublishUnstableGate`. The skeleton's GitLab copy is 734 lines with 13
test functions: the guards, the existing-version refusal, a partial
upload, the rollback, a lost reply, the prune pages, and a dry run that
reads the host and path from `XY_FORGE_HOST` and `XY_REPO_PATH`. Port
them with their fake `curl` and `git`. xy has no test of `contrib/release`
at all: the skeleton's `scripts/release_test.go` (268 lines) runs the real
script against a local bare origin, and covers the first-release refusal,
the bump flags and the tag filters.

---

## `.gitlab-ci.yml`

Source: `assets/_forge/gitlab/.gitlab-ci.yml`.

**14. The gate is `lint` plus `test`, with no race run.**
xy has two verify jobs, `lint` (`make lint`) and `test` (`make test`).
The skeleton has one `check` job that runs `pre-commit run --all-files`,
`make check` and `make race`, each through `nix develop --profile … --command`.
For xy, `make check` already includes lint, test and build, so `lint` and
`test` as separate jobs give faster feedback and are fine. The gap is
`make race`: add a third job, or one more line. xy's `make race` sets
`CGO_ENABLED=1` itself (`fe6b792`), so the pipeline-wide `CGO_ENABLED: "0"`
does not break it.

**15. The `release` job's fallback never fires.**
xy (lines 141-142):

```
- printf '%s\n' "$CI_COMMIT_TAG_MESSAGE" > RELEASE_NOTES.md
- test -s RELEASE_NOTES.md || echo "Release $CI_COMMIT_TAG" > RELEASE_NOTES.md
```

`printf` always writes a newline, so `test -s` is always true, and a tag
with an empty message gets a one-newline body instead of `Release <tag>`.
The skeleton (line 150) tests the variable:

```
- if [ -n "$CI_COMMIT_TAG_MESSAGE" ]; then printf '%s\n' "$CI_COMMIT_TAG_MESSAGE"; else echo "Release $CI_COMMIT_TAG"; fi > RELEASE_NOTES.md
```

Only a tag pushed by hand has an empty message, because `contrib/release`
always writes notes. The fix is still one line.

**16. No `interruptible` and no `timeout`.**
The skeleton marks `check`, `nix-build` and `cross-compile`
`interruptible: true` (lines 83, 94, 107), so a new push cancels the
older pipeline when the project has "auto-cancel redundant pipelines" on.
It sets `timeout: 60m` on `unstable` (line 189). Add both. The project
setting is in the one-time setup (item 19).

**17. No pre-commit cache.**
xy's `lint` clones the pre-commit hook repositories on every pipeline. The
skeleton sets `PRE_COMMIT_HOME: $CI_PROJECT_DIR/.pre-commit-cache` (line
45) and adds a cache entry keyed on `.pre-commit-config.yaml` (lines
66-67) to the `.nix` template. The directory is untracked, and `pre-commit
run` reads only tracked files, so nothing else changes. xy keeps its
`.nix-cache/` and `.go-mod-cache/` entries: they are the same as the
skeleton's.

**18. `release-cli` is deprecated upstream.**
xy and the skeleton pin the same image digest, which keeps it working. A
later bump to `registry.gitlab.com/gitlab-org/cli@sha256:…` (with the
matching `release:` syntax) applies to both. It is deferred, and nothing
is due now.

---

## Docs

**19. The one-time setup is incomplete.**
xy's `docs/tooling.md` ("Unstable track") lists the token, the `unstable`
branch protection and the schedule. It does not list these, and the
skeleton playbook does (`toolsmith doc playbook/release-and-hygiene.md`,
"One-time GitLab setup"):

- protected tags `v*` and `bin-v*`, and protected `stable`: release-tag
  pipelines read the protected cache only when the tags are protected
  (`.nix-cache` sets `require-sigs = false`);
- the project's "Minimum role to use pipeline variables" setting
  (GitLab.com sets "No one allowed" for a new namespace since 17.7), which
  blocks the schedule and `glab ci run --variables`;
- project visibility: public. Installs, `promote-stable` and
  `publish-unstable` fetch anonymously (`git+https` clones the repository),
  so a private project breaks both tracks;
- auto-cancel redundant pipelines, for item 16.

Add them to xy's section, or point it to the playbook text.

---

## `contrib/promote-stable`

**20. The readiness probe is a HEAD, and downloads do not retry.**
xy's `asset_ready` (line 212) runs `curl -fsSLI`, and
`contrib/lib/binary-flake.sh` has no retry (it has no `bf_download`). The
skeleton probes with a 1-byte range GET (`promote-stable`, line 295) and
downloads through `bf_download` (`contrib/lib/binary-flake.sh`, line 47),
which retries for about 70 seconds. The failure that motivated this was
seen on GitHub: a release publishes, and its download URLs answer 404 for
a short time. It is not confirmed on GitLab. Adopt it only if xy sees
"could not download .../SHA256SUMS" after a release. The skeleton's
`--assets-dir` dry run and its forge overrides do not apply to xy, which
is GitLab only and hard-codes its URL shape.

---

## What xy keeps that the skeleton cannot

These stay in xy. Do not remove them to match the skeleton.

- **A second binary, `xyl`.** The cross-compile `SHA256SUMS` line, the
  `upload` loop, the `release` links, the `nix-build` smoke test
  (`./result/bin/xyl version`), the Makefile `build` and
  `check-lite-deps`, and the text that `contrib/release` and the `release`
  links print. The skeleton has one binary by design.
- **The Ky gate block in `publish-unstable`.** xy's change gate watches
  `main` of xy and of Ky: `KY_MODULE`, `KY_REV` (from `git ls-remote`),
  the `ky <sha>` line in `SOURCE`, `go get` and `go mod tidy` in a working
  copy, the `+ky.<ky7>` stamp, the `-<ky7>` package version, and the
  restore of `go.mod` and `go.sum` on exit. The skeleton's gate is one
  marked block that a tool widens with one more `SOURCE` line. Re-apply
  xy's widening inside the skeleton's block when you take items 8 to 11.
- **`make upgrade-ky`, `XY_UNSTABLE_KY_GIT`, and the Ky tests** in
  `scripts/publish_unstable_test.go` (`ky-moved`).
- **C3.1.** The finding stays xy's own. It is a choice about the chassis,
  not a gap in the release kit.
