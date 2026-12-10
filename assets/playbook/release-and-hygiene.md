# Release and hygiene — the whole story, once

The skeleton ships this already wired. This page says **why** each piece
is shaped the way it is, so nobody "simplifies" a load-bearing detail
back out. Read it once per tool, when you are about to cut a first
release or when a lint rule starts feeling arbitrary.

Normative text: CONTRACT.md C6. Everything below is rationale.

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

- `make changelog` → the full history, attached as a release asset;
- `make release-notes TAG=vX.Y.Z` → only that release's slice, header
  stripped, used as the GitHub release body.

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
`contrib/release` runs it with `--wait` after a release from `main`. For
an older release, or one not made from `main`,
`contrib/promote-stable --tag-only vX.Y.Z` writes only the tag.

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
  once: the script refuses a `bin-` tag that origin already has.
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
  not on `main` or not newer than the version `stable` names now.
- **The stable tree has no CI config**, so pushing it starts no pipeline
  on any forge.
- **nixpkgs is pinned to the rev the release was built with**, read from
  the tag's `flake.lock`.

Rejected: a `stable` branch that is the release commit itself (the flake
then builds from source on every install, the trap
xes-harness-models-updater fell into first); a binary cache (a consumer
that sets `inputs.nixpkgs.follows` evaluates a different derivation and
misses the cache, then compiles anyway); a moving `latest` tag (git
treats tags as fixed, and a clone that has the tag does not update it).

`main` and the `vX.Y.Z` tags keep the source flake, so they still build
from source, and the dev shell is unchanged. Protect `stable` on the
forge (no force push, no deletion) and the `bin-v*` tags (no update, no
deletion).

**Forge detection.** `promote-stable` reads the forge from origin's host:
`github.com` is GitHub; `gitlab.*`, `*.gitlab.*` and `gitlab-*` are
GitLab. Any other host is an error, unless one of these applies:

- `TOOLNAME_FORGE=github|gitlab` names the forge, whatever the host;
- `TOOLNAME_FORGE_HOST` replaces the host parsed from origin (an ssh
  alias, for example), and the replacement is a host the script
  recognizes.

`TOOLNAME_REPO_PATH` replaces the `owner/repo` path only. It does not
choose the forge, so it does not by itself clear the error.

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

## Unstable track

`stable` moves only on a release. A Nix user of `main` who wants
a prebuilt binary between releases uses the unstable track. It is not a
release: no tag in the `v` namespace, no changelog, never the Latest
release.

`contrib/publish-unstable` does the work, and `unstable.yml` runs it
daily and on `workflow_dispatch`. In order, it:

1. stops when `unstable` already records this commit (the change gate);
2. runs `make check`, `make race` and `make cross-compile`;
3. creates the prerelease `unstable-<UTC yyyymmddHHMM>-<sha7>` with both
   binaries and `SHA256SUMS`, marked prerelease and not Latest;
4. renders the same binary flake as `promote-stable`, downloads every
   asset anonymously, checks it against `SHA256SUMS` and builds it;
5. commits the flake as a child of `unstable` and pushes it, a plain
   fast-forward that never forces (a failed push deletes the prerelease);
6. prunes `unstable-` prereleases beyond the newest 10.

Install the newest build with:

```
nix profile install 'github:OWNER/toolname?ref=unstable'
```

**The change gate and `SOURCE`.** The `unstable` tree holds a `SOURCE`
file: `toolname <sha>`, `version <stamp>`, `release <prerelease>`. The
gate matches the `toolname <sha>` line, wherever it sits in the file, against `main`'s HEAD. A run on a commit that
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

**Token and protection.** The workflow runs with `permissions:
contents: write` and the default `GITHUB_TOKEN`. Set the forge rules so
that this token can still do its work:

- `unstable`: the rules for `stable` above (no force push, no deletion),
  and nothing more. The workflow pushes `unstable` with its own token, so
  a required pull request or status check makes its fast-forward push
  fail. (`stable` is pushed by `promote-stable` from a maintainer machine,
  not by the workflow.)
- `v*` and `bin-v*` tags: block deletion, force and update;
- `unstable-*` tags: leave unprotected, so pruning can delete them.

**Manual run.** `contrib/release --unstable` starts the workflow for
`origin/main`; `--force-unstable` also sets the force input. Neither tags
or pushes anything from your machine. You can also use `workflow_dispatch`
in the Actions tab. The workflow refuses any ref but the default branch.
To test the build without CI, run `contrib/publish-unstable --dry-run`:
it builds and checks the flake against the local `dist/` and publishes
nothing. It still applies the change gate, so use `--force` to build an
unchanged commit anyway. It needs origin reachable, because the gate
reads `unstable` with `git ls-remote`.

**First run and default branch.** The first run needs a committed
`flake.lock`. `toolsmith new` ships one, so a new tool has it from its
first commit. A tool that predates this, or that deleted it, stops with
"could not read a nixpkgs rev from HEAD's flake.lock" until
`nix flake lock` has run and the result is committed. The workflow and `contrib/release --unstable`
assume the default branch is `main`. A tool with another default branch
edits both.

**Scheduled runs stop.** GitHub disables a scheduled workflow after 60
days without repository activity. A quiet tool's `unstable` then stops
moving; re-enable the workflow from the Actions tab.

**GitLab.** The script and `unstable.yml` are GitHub only. A GitLab-hosted
tool keeps the gate, `SOURCE`, the binary flake, the fast-forward of
`unstable` and the prune logic. It replaces the CI guards
(`GITHUB_ACTIONS`, `GITHUB_REF`, `GH_TOKEN`), the origin parsing, the
upload, list and delete calls (with a generic package), the download URL
and install-ref text, and the workflow (with a scheduled pipeline).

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

**Actions are SHA-pinned** (C6.5). A tag on a third-party action is a
mutable pointer into someone else's repository, and it runs with your
release token. Pin the SHA and keep the version in a trailing comment,
which is what Dependabot expects to update.

Workflows are **copied per tool, not shared by reference** (T17).
Cross-repo workflow coupling cuts against the whole copy-the-contract
posture: a tool must stay buildable and releasable from its own history
alone.

## Auditing an existing tool's release kit

These are advisory backport items, not `toolsmith check` findings, except
where an item says `check` reports it. Each tool adopts them through its
own audit (T17). When you audit a tool, list the ones it lacks:

- no stable track and no `bin-` tags (no `contrib/promote-stable`);
- the old stable kit: `contrib/stable-flake.nix.in` and no
  `contrib/lib/binary-flake.sh`. It lacks the forge overrides, the
  `--assets-dir` dry run, and the stale-branch refusal and tag cleanup in
  `contrib/release`;
- no unstable track (`contrib/publish-unstable` and `unstable.yml`);
- an unanchored cliff `tag_pattern` (the legacy `v[0-9]*`): it lets
  `bin-` tags widen the release notes, silently. `check` reports it under
  C6.2 when the repo has `bin-v*` tags, and still accepts it when the repo
  has none. Fix it with the anchored pattern, as a TOML basic string with
  doubled backslashes (the line the skeleton's `cliff.toml` uses):
  `tag_pattern = "^v[0-9]+\\.[0-9]+\\.[0-9]+$"`, or as a TOML literal
  string: `tag_pattern = '^v[0-9]+\.[0-9]+\.[0-9]+$'`;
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
  exception to the no-cache rule: it is xy's design, and GitLab keeps
  separate caches for protected refs (on by default), so tag and `main`
  pipelines read only a cache that protected refs wrote, provided `v*`
  tags and `main` are protected. Advisory only: on GitHub, a cache added
  to a publishing workflow is the finding to watch for;
- a GitHub `release.yml` tag filter of `v[0-9]*`: a hand-pushed
  `v1.2.3-rc1` then publishes a release whose binaries stamp an earlier
  version, because the Makefile's stamp excludes rc tags. Use
  `tags: ['v[0-9]+.[0-9]+.[0-9]+']`;
- installer steps without `diagnostic-endpoint: ""`: the installer's
  post-job diagnostics upload can time out and fail a job whose real
  work passed;
- a `contrib/promote-stable` readiness probe that uses HEAD (`curl -fsILo`,
  or `curl -fsSLI` in the older inline kit), or asset downloads with no
  retry window (plain `curl -fsSL` in the inline kit; the earlier library
  kit retried only about 15 s). Symptom: a release publishes, but
  `promote-stable` stops with "could not download .../SHA256SUMS", because
  GitHub's download URLs can 404 for a short time after publish. `stable`
  and `bin-vX.Y.Z` then stay put until someone reruns it by hand, and the
  unstable track's downloads are exposed the same way. Port the GET probe
  and `bf_download` from `contrib/lib/binary-flake.sh`.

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

Then run `contrib/promote-stable v0.1.0` once the release workflow has
published the binaries, to create the `stable` branch and `bin-v0.1.0`. After that,
`contrib/release` moves `stable` on every release from `main`. Then run
`contrib/release --unstable` to create the `unstable` branch.

Do this early — at v0.1.0, when nothing depends on it. A release process
first exercised at v1.0 is a release process debugged in public.
