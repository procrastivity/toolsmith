# Release and hygiene — the whole story, once

The skeleton ships this already wired. This page says **why** each piece
is shaped the way it is, so nobody "simplifies" a load-bearing detail
back out. Read it once per tool, when you are about to cut a first
release or when a lint rule starts feeling arbitrary.

Normative text: CONTRACT.md C6. Everything below is rationale.

The skeleton has two forges: `toolsmith new --forge github` (the default)
and `--forge gitlab`. Both follow the rules on this page. Where they
differ, the text says so. GitLab setup that no file can do is in "One-time
GitLab setup" below, and the notes for a self-hosted instance are in
"Self-hosted GitLab".

---

## The one rule

**Pushing an annotated `vX.Y.Z` tag is the only human action in a
release.** Everything else derives from the tag. Any process step that
asks a human to also edit a file, also bump a constant, or also
regenerate a document is a place where the two can disagree, and one day
they will.

## Version comes from the tag, and `--match` is not decoration

```make
VERSION := $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*' --dirty 2>/dev/null || echo dev)
```

The `--match` is load-bearing: it keeps `git describe` inside the
release-tag namespace. Without it, a milestone tag like `phase-1` wins
the describe and the binary stamps `phase-1-10-gabc1234` — a version that
matches no release. The glob wants three dotted parts, and `--exclude
'v*[!0-9.]*'` drops any tag with a character other than a digit or a dot,
so an rc tag (`v1.2.3-rc1`) never becomes the stamp (`bin-vX.Y.Z` never
matched the `v` glob). There is no `--always`: on an untagged repo
`git describe` fails and the stamp is `dev`, not a bare commit sha (the
commit has its own stamp). `contrib/release` and `contrib/publish-unstable` use the same pair
(`contrib/promote-stable` runs no describe; its comment names it). The older form,
`--match 'v[0-9]*' --always`, is still accepted by `check` (D11).
`cliff.toml`'s `tag_pattern` answers the same question for a different
reader, so the two must select the same `vX.Y.Z` namespace. They are not
the same text: `--match` is a glob, and `tag_pattern` is a regex,
anchored as `^v[0-9]+\.[0-9]+\.[0-9]+$`. An unanchored `v[0-9]*` also
matches `bin-vX.Y.Z` (see the Nix section below). `toolsmith check`
compares the two (C6.2).

**Nix stamps the commit; make stamps the tag.** That divergence is
documented in `flake.nix` and deliberately not "fixed". Fixing it means
writing the version into a file, and a second copy of a fact goes stale
in silence. The tag stays the single source of truth (C1.7).

## CHANGELOG.md is generated and never committed

git-cliff builds it from conventional-commit history at release time.
A committed changelog is a copy of the git history that drifts from it,
and reviewers end up arguing about the copy.

Two targets, because they answer different questions:

- `make changelog` → the full history, attached as a release asset (on
  GitHub; the GitLab release attaches none);
- `make release-notes TAG=vX.Y.Z` → only that release's slice, header
  stripped, used as the release body.

The two forges get the body in different ways. On GitHub, `release.yml`
generates the notes again in CI. On GitLab, `contrib/release` runs
`make release-notes` and writes the result into the annotated tag
message. The `release` job reads the message back from
`CI_COMMIT_TAG_MESSAGE`. So git-cliff never runs in GitLab CI, and the
notes cannot differ from the tag the build came from (C6.4).

A tag that someone pushes by hand on GitLab has its own message as the
body. When that message is empty, the body is the line `Release <tag>`.

`release-notes` probes whether the tag ref exists, then picks
`--current` (CI, where the tag push started the run) or `--unreleased
--tag` (a local dry run before tagging). One target, both situations.

## The release workflow re-gates

`release.yml` runs `nix develop --command make check` before it builds
anything. A tag can sit on a commit that never went through branch CI —
a hotfix tagged locally, a tag moved by hand — and the release path is
the last place to notice.

Assets are **named explicitly, never globbed**. `dist/` also holds
`RELEASE_NOTES.md`, which is the release body, not an asset; a glob
attaches it and the release page gets a duplicate of itself. Naming
assets also means a rename fails the release instead of silently
publishing fewer files.

`SHA256SUMS` rides along so a binary fetched with curl can be verified
without trusting the transport.

On GitLab, the release-tag pipeline does the same work. See "The release
path on GitLab" below.

## The GitHub curl installer asset

The skeleton's `scripts/install.sh` is a convenience bootstrap for the
release binaries; it is not the harness projection command. After
cross-compilation has created `dist/`, the release workflow copies the
script to `dist/toolname-install.sh` in a named `installer` step and
passes that path explicitly to `gh release create`. Keep the filename in
the README and workflow identical. Do not glob `dist/`.

`SHA256SUMS` is deliberately generated from **only**
`toolname-darwin-arm64` and `toolname-linux-amd64`. The installer fetches
the selected binary and `SHA256SUMS`, verifies the binary checksum, and
only then installs it. The installer script itself is not in the checksum
file: `curl | sh` executes the downloaded shell script, so users are
trusting the GitHub release asset and HTTPS delivery before the script
can verify the later binary download. Inspect the script/source and use
the trusted release URL; the checksum protects the binary transfer, not
the script bootstrap.

By default the script requests the GitHub `releases/latest/download`
assets. Set `<TOOL>_VERSION` to pin a release tag; set `<TOOL>_BASE_URL`
to use a fork or another GitHub repository (the installer expects the
same release asset layout). `<TOOL>_INSTALL_DIR` overrides the default
`~/.local/bin`. The published asset matrix follows the builds:
Linux amd64 (`toolname-linux-amd64`) and macOS arm64
(`toolname-darwin-arm64`). Do not advertise or invent a Windows asset.

On GitLab, the installer differs from the GitHub copy in its URLs and
comments only. The release pipeline publishes it as `toolname-install.sh`
in the same way. It reads the latest release from
`https://<host>/<path>/-/releases/permalink/latest/downloads/` and a pinned
release (`<TOOL>_VERSION`) from `.../-/releases/<tag>/downloads/`. Its
default `<TOOL>_BASE_URL` is `https://<module>`, because the module is the
project's host and path.

The install script only installs the binary. Users separately run
`toolname install [<harness>]` to project into detected harnesses or one
selected harness. This installer is registered as a project convention
(T37), not a new C6 release requirement: C4.1/C6.4 do not require every
tool or existing repository to ship a curl installer.

## Nix installs the release binary from `stable` and `bin-vX.Y.Z`

A flake input takes one fixed ref. Nix has no "newest `v*` tag" lookup,
so a user who wants the latest release through Nix needs a ref that
moves. That ref is the `stable` branch, and it must install the **same
binary** the installer gets, not a rebuild of the source on the user's
host.

A user who pins one release needs the same thing, and the release tag
cannot give it: the `vX.Y.Z` commit's own flake builds from source (see
below for why).

So each release gets a generated commit beside it, holding a `flake.nix`
rendered from `contrib/binary-flake.nix.in` (through the shared
`contrib/lib/binary-flake.sh`), its `flake.lock`, and a
README. The flake uses `fetchurl` to get `toolname-linux-amd64` and
`toolname-darwin-arm64` from the release, pinned by the hashes in that
release's `SHA256SUMS`. `contrib/promote-stable vX.Y.Z` writes it, tags it
`bin-vX.Y.Z`, and makes it the next commit on the `stable` branch.
`contrib/release` runs it with `--wait` after a release from the default
branch. For an older release, or one not made from the default branch,
`contrib/promote-stable --tag-only vX.Y.Z` writes only the tag.

**`contrib/release` guards the branch.** Before it makes a tag, and before
the gate, the driver reads the current branch's upstream
(`branch.<name>.remote` and `branch.<name>.merge`) and the default branch of
that remote (`git ls-remote --symref <remote> HEAD`). `contrib/release` does
not assume `origin` or `main`: the checks and both pushes use the upstream
remote, and the branch it compares with the default branch is the upstream
branch it pushes to, not the local branch name. `contrib/release` passes
the remote and the default branch to `contrib/promote-stable` with
`--remote` and `--default-branch`, so `stable` moves for a tool whose
default branch is not `main` or whose upstream remote is not `origin`.
`contrib/release` refuses, and creates no tag, in these cases:

- the branch has no upstream. The message names `git push -u <remote>
  <branch>` (the branch is not on the remote yet) and
  `git branch --set-upstream-to=<remote>/<branch>` (it is);
- the default branch cannot be read from the remote;
- the branch's upstream branch is not the remote's default branch. Pass
  `--allow-branch` to release from it anyway (a maintenance branch). Such a
  release never moves `stable`. The flag has no effect on the default
  branch, and `--unstable` refuses it;
- the branch is behind its upstream branch or has diverged from it. The
  message names `git pull --ff-only`.

The last check reads the remote with `git ls-remote <remote>
refs/heads/<upstream-branch>` and fetches nothing. A remote tip equal to
`HEAD` passes. A remote tip that is an ancestor of `HEAD` also passes (the
branch is ahead), because the driver pushes the branch before the tag
(T33). A tip that this clone does not have, or that is not an ancestor of
`HEAD`, refuses. A branch that is not on the remote yet (a side branch with
`--allow-branch`) passes; any other `ls-remote` failure, such as a network
or authentication error, refuses. (A v0.1.9 was once cut from a feature
branch that reached `main` two minutes later: the old warning let it
through, and `stable` did not move. T48.)

**`contrib/release` watches the run.** Just before the tag push, the
driver notes the id of the newest run (or pipeline). After the push, it
looks for a run with a greater id, so an older run of the same commit, such
as one from a tag you deleted and cut again, is never taken for the new one.
It prints the run's web link and a CLI command, and waits for the run.
`gh run watch --exit-status` does the wait on GitHub. `glab` cannot watch a
pipeline by id, so the GitLab driver polls `glab ci get --pipeline-id` and
prints one line for each change of status. When the run passes, the driver
calls `promote-stable --wait 120`: only CDN lag is left. When the run
fails, the driver stops at once. It prints the run link and a command that
shows the failure (`gh run view --log-failed`, or the failed jobs on
GitLab). For a release from the default branch it also prints the resume command,
`contrib/promote-stable --wait 1800 <tag>`. The tag stays pushed and `stable`
does not move. A release from another branch never moves `stable`, so it
prints no resume command. Ctrl-C stops the watch, not the run, and prints
the same hint.

The driver polls the assets for up to 1800 seconds, as it did before the
watch, in three cases: `gh` or `glab` is missing, or not logged in, or it
cannot find the run; the watch cannot tell how the run ended (`gh run
watch` does not work with a fine-grained token; a GitLab pipeline that waits
for a person, three `glab` errors in a row, or a pipeline that runs longer
than `RELEASE_WATCH_TIMEOUT`, 7200 seconds); or you gave `--no-watch`.
`--unstable` watches its run the same way, and starts the run and exits in
those cases.

The details are load-bearing:

- **The flake is written after CI publishes.** A flake that fetches a
  binary must carry the binary's hash, and the hash exists only after
  the release workflow builds it. The tagged commit exists before that,
  and each binary embeds its commit, so the binary flake cannot live in
  the tagged commit.
- **`bin-` keeps the tags out of the release namespace.** `git describe
  --match 'v[0-9]*'` cannot match them, because a glob matches the whole
  tag name. git-cliff does see them: its `tag_pattern` is a regex, and an
  unanchored `v[0-9]*` matches inside `bin-v0.0.4`. The notes of a
  release then span every earlier release, with no error. The anchored
  `tag_pattern` is what keeps the `bin-` tags out. Each tag is written
  once: the script refuses a `bin-` tag that the remote already has.
- **Every asset is checked, not only the host's.** The script downloads
  both binaries and hashes them against `SHA256SUMS` before it commits,
  so a wrong darwin hash cannot ship from a Linux machine. It hashes with
  `sha256sum`, not `nix store prefetch-file`: nix skips the download when
  its store already holds a path with the expected hash.
  GitHub's download URLs can answer 404 for a short time after a
  release is published, so `--wait` probes with a 1-byte range GET, and each download
  retries for about 70 seconds before the script gives up.
- **Each `stable` commit is a child of the previous one.** Every push is
  a plain fast-forward, pushed atomically with its `bin-` tag; the
  script never forces, and it refuses to move `stable` to a tag that is
  not on the remote's default branch or not newer than the version
  `stable` names now.
- **The stable tree has no CI config**, so pushing it starts no pipeline
  on any forge.
- **nixpkgs is pinned to the rev the release was built with**, read from
  the tag's `flake.lock`.

Rejected: a `stable` branch that is the release commit itself (the flake
then builds from source on every install, the trap
an internal tool fell into first); a binary cache (a consumer
that sets `inputs.nixpkgs.follows` evaluates a different derivation and
misses the cache, then compiles anyway); a moving `latest` tag (git
treats tags as fixed, and a clone that has the tag does not update it).

`main` and the `vX.Y.Z` tags keep the source flake, so they still build
from source, and the dev shell is unchanged. Protect `stable` on the
forge (no force push, no deletion) and the `bin-v*` tags (no update, no
deletion).

**The remote and the default branch.** `promote-stable` reads the release
tag from a remote, and pushes `stable` and the `bin-` tag to it.
`--remote NAME` and `--default-branch NAME` name them; `contrib/release`
passes both. Without them the script reads them the way `contrib/release`
does: the remote is the one the current branch tracks, else `origin`, and
the default branch is that remote's `HEAD`
(`git ls-remote --symref <push URL> HEAD`). When it cannot read the default
branch, it refuses before it fetches or pushes anything. So the resume
command that `contrib/release` prints, run from the release branch, reads
the same two. An `--assets-dir` dry run reads no remote.

**Forge detection.** `promote-stable` reads the forge from the host in the
push URL of the remote:
`github.com` is GitHub; `gitlab.*`, `*.gitlab.*` and `gitlab-*` are
GitLab. Any other host is an error, unless one of these applies:

- `TOOLNAME_FORGE=github|gitlab` names the forge, whatever the host;
- `TOOLNAME_FORGE_HOST` replaces the host parsed from the URL (an ssh
  alias, for example), and the replacement is a host the script
  recognizes.

`TOOLNAME_REPO_PATH` replaces the `owner/repo` path only. It does not
choose the forge, so it does not by itself clear the error. When all three
are set, the script does not parse the URL at all, so any URL works (a
local path, for example).

**Dry run.** `contrib/promote-stable --dry-run --assets-dir DIR vX.Y.Z`
renders the flake and builds it from the binaries in `DIR`. It needs no
forge and pushes nothing. Use it to test the template or the script.
`DIR` must hold the release binaries and a `SHA256SUMS` over them.
`make cross-compile` writes the binaries only, so add the sums:

```
make cross-compile
(cd dist && sha256sum toolname-* > SHA256SUMS)
contrib/promote-stable --dry-run --assets-dir dist vX.Y.Z
```

Or download a release's assets with `gh release download vX.Y.Z --dir DIR`.
On GitLab, fetch each file with curl from
`https://<host>/<path>/-/releases/vX.Y.Z/downloads/<asset>`.

## The release path on GitLab

`toolsmith new --forge gitlab` replaces the three GitHub workflows with
one file, `.gitlab-ci.yml`. The one rule does not change: an annotated
`vX.Y.Z` tag is the only human action.

**Which refs start a pipeline.** Branches, merge requests and
`vX.Y.Z` tags (`^v\d+\.\d+\.\d+$`) start one. Any other tag starts
none. That covers the `bin-vX.Y.Z` tags and an rc tag such as
`v1.2.3-rc1`. A branch with an open merge request starts no branch
pipeline, so the merge request pipeline is the only one.

**The jobs.**

| Job | Stage | Runs on | What it does |
|---|---|---|---|
| `check` | verify | branch, merge request, tag | `pre-commit run --all-files`, `make check`, `make race` |
| `nix-build` | build | the same | `nix build`, then `./result/bin/<tool> version` |
| `cross-compile` | build | the same | `make cross-compile`, stages `<tool>-install.sh`, writes `SHA256SUMS` over the two binaries |
| `upload` | release | `vX.Y.Z` tag | sends the two binaries, the installer and `SHA256SUMS` to the Generic Package Registry, package `<tool>`, version = the tag |
| `release` | release | `vX.Y.Z` tag | creates the GitLab Release with `release-cli` |
| `unstable-after-release` | release | `vX.Y.Z` tag, after `release` succeeds | requests an unstable pipeline on the default branch; a failed request is a warning |
| `unstable` | release | default branch, `<TOOL>_UNSTABLE=1` | runs `contrib/publish-unstable` (see "Unstable track") |

Each command in `check` and `cross-compile` runs through `nix develop
--profile "$CI_PROJECT_DIR/.nix-profile" --command`. The `--profile`
flag keeps the dev shell in the cached store between jobs. `toolsmith
check` accepts it as the C6.5 framing. A tag pipeline re-runs the verify and
build jobs, so a tag on an unverified commit still meets the gate.
Assets are named explicitly, as on GitHub. The installer is not in
`SHA256SUMS`, for the reason given in the installer section.

**The release driver.** `contrib/release` runs the same steps as on
GitHub, in this order:

1. refuse a dirty tree, a branch with no upstream, a branch whose upstream is not
   the remote's default branch (unless `--allow-branch`), a tag that exists,
   and a branch that is behind or has diverged from its upstream (see
   "`contrib/release` guards the branch");
2. run `pre-commit run --all-files`, `make check` and `make race`;
3. write the notes with `make release-notes` into the annotated tag;
4. push the branch, then the tag, both to the upstream remote. A failed push deletes the local tag and
   says which push failed;
5. print the pipeline and release URLs (`<web URL>/-/pipelines?scope=tags`
   and `<web URL>/-/releases/<tag>`);
6. watch the tag pipeline with `glab` (see "`contrib/release` watches the
   run"); a failed pipeline stops the script;
7. for a release from the default branch, run `contrib/promote-stable`. It waits 120
   seconds after a pipeline that passed, and 1800 seconds when the script
   did not watch (`--no-watch`, `glab` could not find the pipeline, or the
   watch could not tell how it ended).

The first release is explicit: `contrib/release v0.0.0`. When tags exist
but none is reachable from `HEAD` (a shallow clone, or tags not fetched),
the bump flags say so and do not tell you to cut `v0.0.0`.

**The release pipeline.** After the tag push, `upload` puts each file at
`${CI_API_V4_URL}/projects/${CI_PROJECT_ID}/packages/generic/<tool>/<tag>/<file>`
with `CI_JOB_TOKEN`. The `release` job then links each file with
`direct_asset_path`. Keep that spelling fixed. `promote-stable` and the
installer fetch `<project>/-/releases/<tag>/downloads/<asset>` and
`.../releases/permalink/latest/downloads/<asset>`, and those paths exist
only through `direct_asset_path`.

**The notes.** The `release` job writes `CI_COMMIT_TAG_MESSAGE` to
`RELEASE_NOTES.md` and uses it as the description. See "CHANGELOG.md is
generated and never committed".

**The stable track.** It is the same as on GitHub. `contrib/promote-stable`
reads the forge from the remote's push URL and polls
`https://<host>/<path>/-/releases/<tag>/downloads/`. It writes `bin-vX.Y.Z`
and the `stable` branch. The install refs are
`git+https://<host>/<path>?ref=stable` and
`git+https://<host>/<path>?ref=refs/tags/bin-vX.Y.Z`. The `github:`
shorthand does not apply to GitLab.

**`release-cli` is deprecated upstream.** GitLab now prefers the
`glab`-based release handling. The digest pin keeps the image working.
Later, move to `registry.gitlab.com/gitlab-org/cli@sha256:...` and to the
matching `release:` syntax.

Nothing in the pipeline works until the one-time setup is done. See
"One-time GitLab setup".

## Unstable track

`stable` moves only on a release. A Nix user of the default branch who
wants a prebuilt binary between releases uses the unstable track. It is not a
release: no tag in the `v` namespace, no changelog, never the Latest
release.

`contrib/publish-unstable` does the work, and `unstable.yml` runs it
daily, on `workflow_dispatch`, and after a successful `Release` workflow.
The `workflow_run` event uses the default branch; failed or canceled
releases skip the job without affecting schedule or manual runs. The
release workflow needs no dispatch permission and does not wait for this
build. In order, the unstable job:

1. stops when `unstable` already records this commit (the change gate);
2. runs `make check`, `make race` and `make cross-compile`;
3. creates the prerelease `unstable-<UTC yyyymmddHHMM>-<sha7>` with both
   binaries and `SHA256SUMS`, marked prerelease and not Latest;
4. renders the same binary flake as `promote-stable`, downloads every
   asset anonymously, checks it against `SHA256SUMS` and builds it;
5. commits the flake as a child of `unstable` and pushes it, a plain
   fast-forward that never forces (a failed push deletes the prerelease);
6. prunes `unstable-` prereleases beyond the newest 10.

Every start builds current default-branch HEAD, even when it has advanced
past the release tag. A maintenance-branch release does not change the
source selection, and the change gate skips a commit already published.
Never copy `stable` to `unstable`: the generated histories, `SOURCE` file
and release-asset URLs differ, and both branches accept only fast-forwards.
`contrib/release --unstable` remains the manual entry point on both forges.

Install the newest build with:

```
nix profile add 'github:OWNER/toolname/unstable'
```

Every GitHub Nix ref uses the path form `github:<owner>/<tool>/<ref>`, on
every track: `stable`, `unstable`, `bin-vX.Y.Z` and `vX.Y.Z`. Do not write
`github:<owner>/<tool>?ref=<ref>`. With Nix 2.35, all four path refs
resolve, and the `stable` and `unstable` entries are named `<tool>`, so
`nix profile upgrade <tool>` finds them. The README, `docs/install.md` and
the `publish-unstable` hints all use the path form.

On GitLab, the install ref is
`nix profile add 'git+https://<host>/<path>?ref=unstable'`. The rest of
this section describes the GitHub script and workflow. The GitLab copy
follows it in "Unstable track on GitLab".

**The change gate and `SOURCE`.** The `unstable` tree holds a `SOURCE`
file: `toolname <sha>`, `version <stamp>`, `release <prerelease>`. The
gate matches the `toolname <sha>` line, wherever it sits in the file, against the default branch's HEAD. A run on a commit that
`unstable` already records exits 0 and builds nothing. `--force` (or
`TOOLNAME_UNSTABLE_FORCE=1`) builds anyway. A tool may widen the gate in
its own copy of `publish-unstable`, for example to rebuild when a
first-party dependency moves: the gate is one marked block, and the
extra input goes in as one more `SOURCE` line.

**Pruning.** Only the newest 10 builds stay (`TOOLNAME_UNSTABLE_KEEP`
changes the number). A manual run can set it: the workflow's `keep`
input, or `contrib/release --unstable --keep N`. A low number prunes
older builds at once. A pin to an old `unstable` rev stops working once
its prerelease is pruned, because the flake fetches from that
prerelease. A durable pin uses `stable` or a `bin-vX.Y.Z` tag.

**Token and protection (GitHub).** The workflow runs with `permissions:
contents: write` and the default `GITHUB_TOKEN`. Set the forge rules so
that this token can still do its work:

- `unstable`: the rules for `stable` above (no force push, no deletion),
  and nothing more. The workflow pushes `unstable` with its own token, so
  a required pull request or status check makes its fast-forward push
  fail. (`stable` is pushed by `promote-stable` from a maintainer machine,
  not by the workflow.)
- `v*` and `bin-v*` tags: block deletion, force and update;
- `unstable-*` tags: leave unprotected, so pruning can delete them.

**Manual run.** `contrib/release --unstable` starts the workflow for the
default branch of the upstream remote (`origin` when the branch has none); `--force-unstable` also sets the force input. Neither tags
or pushes anything from your machine. The driver then prints the run link
and watches the run with `gh run watch`. It reads `unstable` with
`git ls-remote` before the run and again after the run passes. When the
branch moved, it prints `Published:` and a link to the releases. When the
branch did not move, the change gate found nothing new: it prints that
`unstable` already recorded the commit and that nothing was published. When
it cannot read the branch, it says so and prints the link without
`Published:`. `--force-unstable` always builds, so it prints `Published:`.
With `--no-watch`, or when `gh`
cannot find the run, it starts the run and exits. You can also use
`workflow_dispatch` in the Actions tab. The workflow refuses any ref but
the default branch.
To test the build without CI, run `contrib/publish-unstable --dry-run`:
it builds and checks the flake against the local `dist/` and publishes
nothing. It still applies the change gate, so use `--force` to build an
unchanged commit anyway. It needs origin reachable, because the gate
reads `unstable` with `git ls-remote`.

The generated `README.md` names the branch the build came from. In CI
that is the default branch the job already checks (`TOOLNAME_DEFAULT_BRANCH`
from the workflow; `CI_DEFAULT_BRANCH` on GitLab). A dry run outside CI
reads it from origin's `HEAD`, and writes `main` when origin names no
branch. The script reads and pushes through `origin` only: CI checkouts
always name the remote `origin`, so a dry run needs the same name.

**First run and default branch.** The first run needs a committed
`flake.lock`. `toolsmith new` ships one, so a new tool has it from its
first commit. A tool that predates this, or that deleted it, stops with
"could not read a nixpkgs rev from HEAD's flake.lock" until
`nix flake lock` has run and the result is committed. The workflow and `contrib/release --unstable`
assume no branch name. The workflow job runs only on the repository's default
branch (`github.event.repository.default_branch`), and `contrib/release`
reads the default branch from the remote. `main` is only a fallback: the
workflow uses it when the event carries no default branch. A tool with
another default branch edits nothing.

**Scheduled runs stop.** GitHub disables a scheduled workflow after 60
days without repository activity. A quiet tool's `unstable` then stops
moving; re-enable the workflow from the Actions tab.

### Unstable track on GitLab

The GitLab copy of `contrib/publish-unstable` keeps the gate, `SOURCE`, the
binary flake, the fast-forward of `unstable` and the prune. It differs from
the GitHub copy in these places:

- **Where it runs.** The `unstable` job in `.gitlab-ci.yml`. A pipeline on
  the default branch with `<TOOL>_UNSTABLE=1` runs only that job: every
  other job has a rule that skips it. The job accepts the `schedule`, `web`
  and `api` sources, plus `pipeline` for the release handoff. It has
  `resource_group: unstable`, so two runs never race to move the branch,
  and `timeout: 60m`.
- **After release.** The tag-only `unstable-after-release` job needs the
  successful `release` job, then calls `POST projects/:id/trigger/pipeline`
  with `token=$CI_JOB_TOKEN`, `ref=$CI_DEFAULT_BRANCH` and
  `variables[<TOOL>_UNSTABLE]=1`. This ordinary job needs no stored trigger
  token and forwards no global variables. The new pipeline's source is
  `pipeline`. Do not use same-project `trigger:project`: GitLab rejects
  that bridge with `invalid_bridge_trigger`, even when CI lint passes.
  `allow_failure: true` keeps a failed start from failing the release;
  there is no wait for the unstable build. After the first release, check
  this job's status in the tag pipeline, not only the pipeline's overall
  success: an allowed failure is only a warning.
- **Guards.** The script stops unless `GITLAB_CI` is `true`, the commit
  branch equals `CI_DEFAULT_BRANCH` (and that variable is not empty), the CI
  variables it reads are set, `<TOOL>_UNSTABLE_TOKEN` is set, and the tree
  is clean.
- **Publication.** The builds go to the Generic Package Registry as package
  `<tool>-unstable`, version `unstable-<UTC yyyymmddHHMM>-<sha7>`, with
  `CI_JOB_TOKEN`. It creates no tag and no GitLab Release, so
  `permalink/latest` stays on the newest release.
- **The token.** A job token cannot delete a package or push a branch. So
  the script pushes `unstable`, rolls back and prunes with the project
  access token `<TOOL>_UNSTABLE_TOKEN`. The token sits in the push URL and
  git strips it from error text. It must be masked and protected.
- **Rollback.** When the push of `unstable` fails, the script deletes the
  package version this run uploaded. It does not delete when `unstable` on
  origin already names the new commit (a lost reply). It refuses a version
  that already exists, so it never deletes one it did not create.
- **Pruning.** The prune lists the packages through the API and keeps the
  newest 10. `<TOOL>_UNSTABLE_KEEP` changes the number. It needs `jq`, which
  the dev shell has. A failed prune is a warning: the build is already
  published.
- **First run.** The gate and the first-run rule are the same as on GitHub:
  a committed `flake.lock` is required.

**Manual run.** `contrib/release --unstable` runs
`glab ci run -b <default-branch> --variables <TOOL>_UNSTABLE:1`. `--force-unstable` adds
`--variables <TOOL>_UNSTABLE_FORCE:1`. `--keep N` adds
`--variables <TOOL>_UNSTABLE_KEEP:N`. All three need `glab`, logged in once
with `glab auth login --hostname <host>` (it is not in the dev shell), and start a
pipeline on the default branch of the upstream remote (`origin` when the
branch has none). They tag and push nothing. The driver then
prints the pipeline link and polls the pipeline until it ends. It reads
`unstable` with `git ls-remote` before the pipeline and again after the
pipeline passes. When the branch moved, it prints `Published:` and a link
to the packages. When the branch did not move, the change gate found
nothing new: it prints that `unstable` already recorded the commit and that
nothing was published. When it cannot read the branch, it says so and prints
the link without `Published:`. `--force-unstable` always builds, so it
prints `Published:`. With
`--no-watch`, or when `glab` cannot find the pipeline or cannot tell how it
ended, it starts the pipeline and exits. You can also use
"Run pipeline" on the default branch with the variables, "Play" on the schedule, or
`glab schedule run <schedule-id>`. To test without CI, run
`contrib/publish-unstable --dry-run`, as on GitHub.

**Branch and tag protection.** See "One-time GitLab setup", step d. The `unstable`
tree has no CI config, so its pushes start no pipeline.

## One-time GitLab setup

`toolsmith new --forge gitlab` prints a checklist that points here. None of
these steps is in the repository, because CI cannot do them for itself. Do
them once per project, in this order: each step needs the one before it.
`new` sets no remote, so the project must exist before anything else can
run. In the steps, `<TOOL>` is the environment prefix: the tool name in
upper case, with underscores for hyphens (`DOCKER_EXTRAS`).

**a. The runner.**
Use a Linux runner with the Docker executor. Every job sets `image:`. The
`nixos/nix` image runs the Nix jobs, and the `upload` and `release` jobs use
other images. A shell executor does not apply. Register it before the
first push, or the first pipeline waits for a runner.

**b. The project.**
Create the project at `https://<module>`. Its path must equal the module,
because the installer, the README and the Nix refs are built from it. Run
`make deps` in the new tool and commit the updated files first: it tidies
dependencies and replaces the skeleton's placeholder `vendorHash` in
`flake.nix`. The `nix-build` job needs that pin on the first push. Do not
commit `vendor/` (T44). The commit needs a git identity: set
one in the repository the way you normally do. Add the project as `origin`,
and push `main`.

**c. Project visibility.**
Make the project public. The curl installer, both Nix tracks (`git+https`
clones the repository), `promote-stable` and `publish-unstable` all fetch
without credentials. On a private or internal project, `promote-stable`
waits and fails, and `publish-unstable` fails closed and rolls back. If the
instance restricts Public visibility (Admin, Settings, General, Visibility
and access controls), ask an administrator first. Then check that CI/CD,
Releases and Package registry are on (Settings, General, Visibility,
project features, permissions): the release assets and the
`<tool>-unstable` packages live in the Generic Package Registry.

**d. Protected refs.**
Keep `main` protected. GitLab protects the default branch when the first
push creates it (an empty project has no protected branch until then), so
confirm it after that push. The `unstable` job runs on the default branch and needs
the protected token from step f. Protect these as well:

- tags `v*` and `bin-v*`: allowed to create, Maintainers;
- branches `unstable` and `stable`: allowed to push, Maintainers; allowed
  to merge, no one; force push off.

Why this matters: GitLab keeps separate caches for protected and
unprotected refs. A pipeline on a protected ref reads only a cache that a
protected ref wrote. The pipeline sets `require-sigs = false` for the
`.nix-cache/` store, so a poisoned cache would put unsigned paths into a
build that publishes binaries. With `v*` tags and `main` protected, a
branch pipeline cannot write the cache that a release-tag or `unstable`
pipeline reads. (The GitHub overlay avoids the question: its publishing
workflows take no cache.)

**e. Pipeline variables: the minimum role.**
Open Settings, CI/CD, Variables, and find "Minimum role to use pipeline
variables". GitLab.com sets it to "No one allowed" for a new project in a
new namespace since GitLab 17.7. A self-managed instance sets its own
default: it was Developer on GitLab 19.5.3-ee. Read the value in the
project (`ci_pipeline_variables_minimum_override_role` in the project
API). A schedule's variables, a manual run's variables,
`glab ci run --variables` and the release handoff's trigger API variables
are all pipeline variables. The person who pushes the release tag owns
the job-token-triggered pipeline and must meet this minimum role. With
"No one allowed", none of these starts can set `<TOOL>_UNSTABLE`.
Set the role to Maintainer, unless it is already Developer or Maintainer.

**f. The project access token.**
Create a project access token: role Maintainer, scopes `write_repository`
and `api`. Save it as the CI/CD variable `<TOOL>_UNSTABLE_TOKEN`, with
"Mask variable" and "Protect variable" on. `publish-unstable` pushes
`unstable`, rolls back and prunes with it. Uploads use the job token.
Masking keeps it out of job logs. Protecting limits it to pipelines on
protected refs, which step d arranged. The token expires (by default
within 365 days; Maintainers get an email 7 days before). Note the date:
after it, the `unstable` job fails at the push.

**g. The schedule.**
Add a pipeline schedule on the default branch, for example daily at 06:00, with the
variable `<TOOL>_UNSTABLE` set to `1`. To keep a number of builds other
than 10, add `<TOOL>_UNSTABLE_KEEP`. A blank value means 10. For manual
runs (`contrib/release --unstable`), install `glab` and run
`glab auth login --hostname <host>` once. `glab` is not in the dev shell.

**h. The first release.**
Run `contrib/release v0.0.0`. The bump flags refuse until a release tag
exists. Then watch `https://<host>/<path>/-/pipelines`. When the release
exists, `promote-stable` creates `stable` and `bin-v0.0.0`.

Two project settings remain, and the checklist does not list them:

- **Auto-cancel redundant pipelines.** `interruptible: true` on the verify
  and build jobs takes effect only when this is on (Settings, CI/CD,
  General pipelines). With it on, a new push cancels the older pipeline on
  the same branch. It mirrors the `cancel-in-progress` of the GitHub
  workflow. The `upload`, `release` and `unstable` jobs are not interruptible.
- **Network-isolated runners.** The Nix jobs fetch from `cache.nixos.org`, and
  `pre-commit` clones its hook repositories from their git hosts. A runner with no
  internet needs a mirror for each, or a warm pre-commit cache
  (`.pre-commit-cache/`, keyed on `.pre-commit-config.yaml`).

When the setup is complete, a push to a branch runs `check`, `nix-build`
and `cross-compile`. A manual pipeline on the default branch with `<TOOL>_UNSTABLE=1`
runs only `unstable`.

## Self-hosted GitLab

Three things differ on a private or self-hosted instance.

**`GOPRIVATE`.** The module path is the repository's host and path, for
example `gitlab.example.com/team/tool`. Set `GOPRIVATE` only when a Go
command must fetch a module from a host the public Go proxy cannot reach.
That happens in two cases:

- someone runs `go install gitlab.example.com/team/tool/cmd/tool@vX.Y.Z` or
  `go get` for the tool itself;
- the tool depends on another module on a private host, and you run
  `make deps` or `go get` to add or update it.

Set it to the host, for example
`go env -w GOPRIVATE=gitlab.example.com`. It also skips the checksum
database. A tool that no one installs with `go install` and that has no
private dependency needs no `GOPRIVATE`. Source builds fetch modules: the
skeleton pins `vendorHash` in `flake.nix` and does not commit `vendor/`
(T44). Run `make deps` after changing dependencies. Its
`contrib/update-vendor-hash` script computes the pin automatically, and the
`vendor-hash` pre-commit hook runs it when `go.mod` or `go.sum` changes.
If it changes `flake.nix`, review and stage the result, then commit again;
`SKIP=vendor-hash` skips the hook for one commit. CI's `nix build` checks
the pin on both forges. A private module dependency cannot be fetched by
Nix's fixed-output build; record a vendoring exception for that tool when
needed (T44). Users install the tool with the curl
installer or with the `stable` and `unstable` flakes, which fetch prebuilt
binaries and run no `go` command.

**Nix install refs.** The `github:` shorthand does not apply. Use the
`git+https` form, with the same host and path as the module:

```
nix profile add 'git+https://<host>/<path>?ref=stable'
nix profile add 'git+https://<host>/<path>?ref=refs/tags/bin-vX.Y.Z'
nix profile add 'git+https://<host>/<path>?ref=unstable'
```

Write the path without `.git`. With Nix 2.35, an entry added from
`git+https://<host>/<path>.git?ref=stable` gets the full URL as its name,
so `nix profile upgrade <tool>` prints "Package name '<tool>' does not
match any packages in the profile" and exits 0 without an upgrade. Without
`.git`, the entry is named `<tool>`. The cost is a harmless "redirecting
to …/<path>.git/" warning. `promote-stable` and `publish-unstable` drop a
trailing `.git` from the remote URL for this reason. Keep the single
quotes too: zsh reads an unquoted `?` as a glob.

`stable` is the latest release, `refs/tags/bin-vX.Y.Z` pins one, and
`unstable` is the newest unstable build. The generated flakes fetch the
binaries from the registry, so the project must be public (step c of
"One-time GitLab setup"). The GitLab `docs/install.md` that `new` writes uses
these refs, with `https://<module>` as the base.

**A port in the URL.** A Go module path cannot carry a port, so
`toolsmith new --forge gitlab` refuses `host:8443/group/project`. Use the
host without the port as the module. Then do these steps:

- edit the default of `<TOOL>_BASE_URL` in `scripts/install.sh`, and the
  URLs in `README.md` and `docs/install.md`, to include the port, for example
  `https://gitlab.example.com:8443/group/project`;
- leave `contrib/publish-unstable` as it is. It builds its URLs from
  `CI_SERVER_FQDN` (GitLab 16.10 and later), which keeps the port, and
  falls back to `CI_SERVER_HOST`, which drops it;
- for `contrib/promote-stable`, an https remote URL with a port needs no
  override: the script keeps the port, and drops any `user@` or
  `user:token@` prefix. An ssh URL loses its port, because the ssh port
  is not the web port, so set `<TOOL>_FORGE_HOST=<host>:<port>` when you
  run it. If the host name does not start with `gitlab.`, also set
  `<TOOL>_FORGE=gitlab`. Set them in the environment of `contrib/release`,
  which runs `promote-stable`.

## CI never publishes

`ci.yml` runs pre-commit, `make check`, `make race`, `nix build`, and
the cross-compile matrix, each through `nix develop --command` so local
and CI run the same tools at the same versions. `release.yml` runs the
same gate (pre-commit, `make check`, `make race`) before it builds.
`ci.yml` never publishes (C6.5 names it). Publishing lives only in the
tag-triggered `release.yml`, with one exception: `unstable.yml` also
publishes, as the track above describes. It writes no `v` tag (it does create an `unstable-*` tag with each
prerelease) and no Latest release, and it publishes only from the default branch. One code
path writes releases.

On GitLab, `.gitlab-ci.yml` holds both CI and the release pipeline, so the
rule becomes a rule about jobs. The verify jobs run through `nix develop
… --command`. The `upload` and `release` jobs run only for a `vX.Y.Z` tag.
The `unstable` job is the one exception, as `unstable.yml` is on GitHub: it
runs only on the default branch, and it writes no `v` tag and no Latest
release (C6.5, T42). Every `image:` and every `services:` entry is pinned by
digest (T43). Pin the digest and keep the tag beside it in the line, so a
reader sees the intent. `toolsmith check` audits the framing and the
digests. The publish-job rule is read, not checked.

**When `make race` takes more than 10 minutes in one package.** `go
test` stops each package after 10 minutes and panics with a stack dump.
The skeleton keeps that default on purpose. For a typical tool, `make
race` takes less than a minute, so a hung test fails in 10 minutes and
does not hold a pull request until the forge stops the job. `ci.yml`
runs `make race` on each pull request and each push to `main`. On
GitLab, the `check` job runs it in each branch, merge request and tag
pipeline. So a slow package shows on its first pull request. A tool that
removed `make race` from its CI finds a slow package late, in the
release or unstable run.

The race detector makes tests slower, and a hosted runner is slower than
a workstation. The usual cause is a store on `modernc.org/sqlite` that
migrates a new database for each test and runs its tests in series.
When a package takes more than 10 minutes on the runner, fix the tests
first:

- mark the tests `t.Parallel()`, with one database each;
- migrate one template database once, close it, and copy the file for
  each test.

Only when that is not enough, add `-timeout` to the `race` target, for
example `CGO_ENABLED=1 go test -race -timeout 45m ./...`. Then set each
job limit above that timeout, with time for the other steps in the job.
For example, with `-timeout 45m`, set the `unstable` job to 75 minutes.
A hung test then panics with a stack dump before the forge stops the
job. The limits are:

- GitHub: `unstable.yml` sets `timeout-minutes: 60` on the `unstable`
  job. The `check` job in `ci.yml` and the `release` job in
  `release.yml` set no limit, so GitHub's default of 360 minutes
  applies.
- GitLab: the `unstable` job sets `timeout: 60m`. The `check` job sets
  no limit, so the project's job timeout applies (Settings > CI/CD >
  General pipelines, 60 minutes by default). Add `timeout:` to `check`
  or raise the project timeout. No job runs longer than its runner's
  maximum timeout.

**Actions are SHA-pinned** (C6.5). A tag on a third-party action is a
mutable pointer into someone else's repository, and it runs with your
release token. Pin the SHA and keep the version in a trailing comment,
which is what Dependabot expects to update. Container images are pinned
the same way (T43): the `container:` and `services:` images of a job and
every `uses: docker://` step need an `@sha256:` digest. `check` reads
`ci.yml` and `release.yml` for them.

Workflows are **copied per tool, not shared by reference** (T17).
Cross-repo workflow coupling cuts against the whole copy-the-contract
posture: a tool must stay buildable and releasable from its own history
alone.

## Auditing an existing tool's release kit

These are advisory backport items, not `toolsmith check` findings, except
where an item says `check` reports it. Each tool adopts them through its
own audit (T17). When you audit a tool, list the ones it lacks in the
tool's `.toolsmith/backport.md`. `contrib/fleet-audit` in toolsmith reads
each default branch (T49) and covers only these items of the list: the stable
track and the old stable kit (column T39), the unstable track (T41) and the
unanchored cliff `tag_pattern` (C6.2). The other items are not audited; check
them by hand. Mark each item with a status line on the first non-blank line
after its heading (`**N. Title (Cx.y).**`, which may wrap): `Status: open` or
`Status: declined — <reason>`, optionally followed by `; backlog <entry-id>`.
An item without a status line counts as `unmarked`. Remove an item when its fix
lands: git history keeps it. The audit still counts an older
`Status: landed <commit>` line, which marks an item to remove.
To review the items of every tool at once, follow
`toolsmith doc playbook/fleet-review.md`.

- no stable track and no `bin-` tags (no `contrib/promote-stable`);
- the old stable kit: `contrib/stable-flake.nix.in` and no
  `contrib/lib/binary-flake.sh`. It lacks the forge overrides, the
  `--assets-dir` dry run, and the stale-branch refusal and tag cleanup in
  `contrib/release`;
- no unstable track (`contrib/publish-unstable` and `unstable.yml`, or the
  `unstable` job in `.gitlab-ci.yml`);
- an unanchored cliff `tag_pattern` (the legacy `v[0-9]*`): it lets
  `bin-` tags widen the release notes, silently. `check` reports it under
  C6.2 when the repo has `bin-v*` tags, and still accepts it when the repo
  has none. Fix it with the anchored pattern, as a TOML basic string with
  doubled backslashes (the line the skeleton's `cliff.toml` uses):
  `tag_pattern = "^v[0-9]+\\.[0-9]+\\.[0-9]+$"`, or as a TOML literal
  string: `tag_pattern = '^v[0-9]+\.[0-9]+\.[0-9]+$'`;
- a `contrib/release` that only warns about a branch that is not `main`, or
  that checks the branch against `origin` with `git fetch`. The skeleton's
  driver reads the upstream and the remote's default branch, refuses a
  release from any other branch unless `--allow-branch`, refuses a branch
  with no upstream, checks the branch against its upstream with a read-only
  `git ls-remote` (T48), and pushes to the upstream remote. Backport the
  guard, the check, the usage text, and the default branch in the
  unstable dispatch and the `stable` condition;
- a `contrib/promote-stable` that names `origin` and `main`. It refuses a
  release from a tool whose default branch or upstream remote has another
  name, after `contrib/release` has pushed the tag, so `stable` does not
  move. The skeleton's script takes `--remote` and `--default-branch`,
  reads them the way `contrib/release` does when they are absent, and uses
  them for every query, fetch and push (T48). Backport the options, the
  default-branch read, and the call in `contrib/release` that passes
  both;
- a first release that is not explicit: `contrib/release --major`,
  `--minor` or `--patch` with no release tag silently picks `v0.0.1` or
  `v1.0.0`. The skeleton's driver refuses and names the explicit form
  (`contrib/release v0.0.0`; `usage` says so too). A local, unpushed
  `v0.0.0` baseline tag still works with `--patch`. Backport the
  refusal, the usage text and the `CURRENT` lookup;
- `git describe` without the strict pair: `--match 'v[0-9]*'` with
  `--always`, in the Makefile, `contrib/release` or
  `contrib/publish-unstable`. rc tags (`v1.2.3-rc1`) and two-part tags (`v1.2`) can then reach the
  stamp, and an untagged build stamps a bare sha. Use
  `--match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*'` and no
  `--always` in every file that runs `git describe`, so the stamp is `dev`
  when there is no tag. `check` accepts both forms (D11), and a Makefile
  with the pair and `--always` too, so it reports nothing here;
- no CI caches. On GitHub, `ci.yml` has no Nix-store cache
  (`nix-community/cache-nix-action`) and no Go cache (`actions/cache`),
  both SHA-pinned, both saved only by pushes to `main`. `release.yml` and
  `unstable.yml` take no cache on purpose: they publish what they build,
  and a restored cache is input nothing verifies. On GitLab,
  `.gitlab-ci.yml` caches `.nix-cache/` keyed on `flake.lock` and
  `.go-mod-cache/` keyed on `go.sum`, and its publishing jobs
  (`cross-compile`, `unstable`) use them too. That is the one deliberate
  exception to the no-cache rule: it comes from the tool the GitLab kit was ported from, and GitLab keeps
  separate caches for protected refs (on by default), so tag and `main`
  pipelines read only a cache that protected refs wrote, provided `v*`
  tags and `main` are protected. Advisory only: on GitHub, a cache added
  to a publishing workflow is the finding to watch for;
- a GitHub `ci.yml` that restores the Nix store with
  `nix-community/cache-nix-action` after
  `DeterminateSystems/nix-installer-action` and does not turn off store
  optimisation. The installer sets `auto-optimise-store = true` on Linux.
  The saved store then holds hard links into `.links/`, and a restore
  skips `.links`. Tar prints thousands of "Cannot hard link to
  .../nix/store/.links/..." errors. The action logs a warning and
  succeeds, and Nix later fails on a missing path (for example
  `.../source/flake.nix does not exist`). In every job that uses the
  action, backport these five changes:
  1. Give the installer `extra-conf: auto-optimise-store = false`.
  2. Add a guard step before the cache. It sets `usable=true` only when
     `nix config show auto-optimise-store` prints `false`, and the cache
     step runs `if: steps.<guard>.outputs.usable == 'true'`. Do not read
     `nix.conf`: it still says `true`.
  3. Change the key prefix to `nix-v2-` in `primary-key` and
     `restore-prefixes-first-match`.
  4. Give the cache step an `id`. Add a step after it that fails with an
     `::error::` when `steps.<id>.outputs.hit == 'true'` and
     `steps.<id>.outputs.restored-key == ''`.
  5. List the old entries with `gh cache list --key nix-<os>-` (keys with
     no `v2`). Delete each with `gh cache delete <key>`. Do not use
     `--all`: it also deletes the Go caches.

  Advisory only;
- a GitHub `release.yml` tag filter of `v[0-9]*`: a hand-pushed
  `v1.2.3-rc1` then publishes a release whose binaries stamp an earlier
  version, because the Makefile's stamp excludes rc tags. Use
  `tags: ['v[0-9]+.[0-9]+.[0-9]+']`;
- installer steps without `diagnostic-endpoint: ""`: the installer's
  post-job diagnostics upload can time out and fail a job whose real
  work passed;
- a `contrib/release` that does not watch the CI run. After the tag push it
  calls `contrib/promote-stable --wait 1800` at once, so a failed
  `release.yml` or tag pipeline shows only when the 30-minute asset poll
  times out; `--unstable` starts the run and exits. Backport the run
  lookup (with the id floor taken before the push), the run block, the
  watch (`gh run watch --exit-status`, or the `glab ci get` poll on
  GitLab), the `--no-watch` flag, the Ctrl-C message and the short `--wait`
  after a run that passed. Keep the fallback to the
  asset poll when `gh` or `glab` is missing or not logged in (T46);
- an unstable track with no release handoff. `stable` moves on each
  release, but `unstable` moves only on its schedule or a manual start, so
  for up to a day after a release the unstable track is older than
  `stable`. On GitHub, add a `workflow_run` trigger for the completed
  `Release` workflow to `unstable.yml`, and add
  `(github.event_name != 'workflow_run' || github.event.workflow_run.conclusion == 'success')`
  to the job's default-branch condition. On GitLab, add the tag-only
  `unstable-after-release` job (`needs: [release]`, `allow_failure: true`),
  which calls `POST projects/:id/trigger/pipeline` with `CI_JOB_TOKEN`, and
  let the `unstable` job accept the `pipeline` source. Do not use a
  same-project `trigger:project` bridge: GitLab rejects it with
  `invalid_bridge_trigger`. The tag pusher must meet
  `ci_pipeline_variables_minimum_override_role`. After the first release,
  read the handoff job's own status, because an allowed failure leaves the
  pipeline green. A tool with no unstable track adds the track first.
  Advisory only (T47);
- a `contrib/promote-stable` readiness probe that uses HEAD (`curl -fsILo`,
  or `curl -fsSLI` in the older inline kit), or asset downloads with no
  retry window (plain `curl -fsSL` in the inline kit; the earlier library
  kit retried only about 15 s). Symptom: a release publishes, but
  `promote-stable` stops with "could not download .../SHA256SUMS", because
  GitHub's download URLs can 404 for a short time after publish. `stable`
  and `bin-vX.Y.Z` then stay put until someone reruns it by hand, and the
  unstable track's downloads are exposed the same way. Port the GET probe
  and `bf_download` from `contrib/lib/binary-flake.sh`;
- component-target receipt code from before T45: `receiptProblems` in
  `internal/harness/plan.go` refuses with "missing or duplicate receipt
  component". A release that adds a component then leaves every earlier
  install `incompatible`, and `install` exits 3 until someone edits the
  receipt by hand. Port `evidenceProblems`, `presentDestination`,
  `readEvidence`, `receiptHas` and their callers in `Inspect` and
  `prepare` from the skeleton's `internal/harness`, with the
  `TestGeneratedOwnershipAddedComponent` and `added-boundary` cases of
  `ownership_e2e_test.go`. ky-tavily, lds and a private GitLab tool carry this code; a tool
  with only legacy tree targets does not. That GitLab tool then drops its "Adding a
  skill later" limit and changes
  `TestLifecycle_AddedSkillMakesTheReceiptIncompatible` to expect
  `stale`. Advisory only: `check` does not audit C4 ownership.

## Conventional commits from commit one

Not because the format is pleasant, but because git-cliff needs it and
retrofitting it means rewriting history you have already published. The
commit-msg hook (`contrib/check-commit-msg`) enforces it locally from
the first commit.

**`make hooks` installs both hook types:**

```
pre-commit install --hook-type pre-commit --hook-type commit-msg
```

The commit-msg stage does **not** install with pre-commit's default, so
a repo that runs plain `pre-commit install` has a commit-msg hook in its
config that never fires. wip shipped exactly that gap for months; ste9
found it; the skeleton ships the fix (T15). The checker tests for it.

The full test suite is deliberately **not** a per-commit hook. Running
tests before pushing is a norm; making it a commit gate trains people to
pass `--no-verify`, which disables the fast checks too.

## Lint posture

golangci-lint schema v2, `default: none`, then an explicit enable list:
`govet staticcheck errcheck unused revive forbidigo`, with gofumpt as
the formatter. Starting from none and adding is a decision per linter;
starting from the default set and disabling is an argument per linter,
repeated at every upgrade.

The forbidigo rules ban `fmt.Print`, `fmt.Println`, and `fmt.Printf`.
That is the mechanical half of the streams discipline (C2.1) — the
structural half is that every verb receives its writer pair at
construction. `Fprint*` variants take an explicit writer and stay
allowed.

## `.gitignore` and tool-generated directories

Cover `/CLAUDE.local.md`, build output, and Nix litter. Beyond that, any
directory the tool generates inside a user's repo (wip's `.wip/`) needs
an **explicitly decided** ignore posture, written down. wip's landed in
`.git/info/exclude`, which is per-clone, invisible to collaborators, and
in tension with its own doctor check that refuses a tracked `.wip/`. A
decision recorded in the repo is fine; an accident of local git config
is not (C6.8).

## Cutting the first release

```
make check                       # green
make release-notes TAG=v0.1.0    # read what the release will say
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

`contrib/release` does the same and more (the local gate, the notes in the
tag message, branch then tag). Its first release is explicit:
`contrib/release v0.1.0`. `--major`, `--minor` and `--patch` refuse to run
until a release tag exists, so a first release cannot land on an accidental
version.

On GitLab, run `contrib/release v0.0.0` (or any explicit `vX.Y.Z`) after
the one-time setup above.

Then run `contrib/promote-stable v0.1.0` once the release workflow has
published the binaries, to create the `stable` branch and `bin-v0.1.0`. After that,
`contrib/release` moves `stable` on every release from the default branch. Then run
`contrib/release --unstable` to create the `unstable` branch.

Do this early — at v0.1.0, when nothing depends on it. A release process
first exercised at v1.0 is a release process debugged in public.
