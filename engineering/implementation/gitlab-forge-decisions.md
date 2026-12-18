# `gitlab-forge` — decisions this Matter made

The goal: `toolsmith new --forge gitlab` makes a tool whose CI, release,
installer, stable track and unstable track work on a self-hosted GitLab
with no hand port. `toolsmith check` audits a GitLab tool as fully as a
GitHub tool. The GitHub path does not change. Toolsmith's own repo stays
on GitHub.

**Status: D1–D4 accepted 2026-12-09. The owner approved the v1.8 contract
text and T42 on 2026-12-09 (step-37).** The contract text (CONTRACT.md v1.8)
and decision T42 ([ADR-0019](../decisions/0019-gitlab-forge.md)) carry the design. Later Stages implement it
and add their own sections here.

## Sources

- **The source tool**, a private GitLab-hosted tool (HEAD `8add08c`). It
  is the primary source. It has the newest GitLab pipeline and the only GitLab
  unstable track.
  - `.gitlab-ci.yml`: `f6b9426` (first pipeline), `1a6ee83` (unstable
    job), `d623698` (let `glab ci run` start the unstable job).
  - `contrib/release`: `09be7b2` (port), `8b85954` (SIGPIPE), `367e849`
    (`--unstable` and `--force-unstable`).
  - `contrib/publish-unstable`: `1a6ee83`.
  - `scripts/install.sh`: `db8be49` (ship it as a release asset),
    `d05375a` (hardening).
  - `docs/tooling.md`, "Unstable track": `1a6ee83`.
  - Its release handoff document, decisions R1–R9 (`60e871e`).
    R1 sets the module path to the repository host path. R7 follows
    the origin tool's `bin-vX.Y.Z` tag plus `stable` branch. R8 forbids a GitHub
    mirror or fan-out.
  - `9d41d5a`: the stricter `git describe` pair in the Makefile
    (`contrib/release` had it from `09be7b2`). The anchored
    `tag_pattern` dates from `3588b23`.
- **The origin tool**, a second private GitLab-hosted tool (HEAD
  `524f500` on main, the comparison snapshot; it predates the cliff fix
  below). It is the secondary source: the project that the source tool
  ported its pipeline from.
  - `2de354f`: replaced the GitHub workflows with `.gitlab-ci.yml`.
  - `46c9e36` (the `stable` branch) and `26e7d05` (the `bin-vX.Y.Z`
    tags).
  - `9875f59`, merged by MR !19 as `805c911` and first released in
    v0.1.8, whose body has one section: anchors `tag_pattern`. See
    finding 8.

## Decisions

### D1 — How `new` chooses the forge

**Decision.** `toolsmith new` takes an explicit `--forge github|gitlab`
flag. The default is `github`, so every existing golden stays
byte-identical. With `gitlab`, `--module <host>/<path>` is required. The
repository web URL is `https://<module>` (the source tool's decision R1 uses this shape).
`new` refuses a `github.com/...` module with `--forge gitlab`.

**Rejected: detect the forge from the module host.** The `custom-module`
golden uses `example.com/x/acme`, which matches no forge. Detection would
either guess or break that case.

### D2 — How the skeleton holds two forges

**Decision.** Whole-file overlays. `assets/_skeleton/` keeps the shared
files. The forge-specific files move to `assets/_forge/github/` and
`assets/_forge/gitlab/`. The GitHub files move but do not change, so the
GitHub output stays byte-identical and existing tools get no backport
diff. A test checks two things:

- The regions both forges share (the change gate, the build, the flake
  render, the commit) stay identical across the two `publish-unstable`
  copies.
- The two `install.sh` copies differ only in the URL block.

**Rejected: one script per tool that sources a `contrib/lib/forge.sh`
from the overlay.** It shares more code. But it changes the shape of
every GitHub script, so every existing tool gets churn.

### D3 — Contract change

**Decision.** CONTRACT.md v1.8 and decision T42. The change is additive
(T20), so every existing tool conforms with no change, with the one
exception in finding 8. The v1.8 text is in CONTRACT.md. In short:

- C1.1: "CI" means `.github/workflows/ci.yml` or `.gitlab-ci.yml`.
- C6.4: the release pipeline is `release.yml` or the release-tag jobs in
  `.gitlab-ci.yml`. On GitHub, CI generates the notes. On GitLab, they
  come from the annotated tag.
- C6.5: on GitLab, `.gitlab-ci.yml` holds CI and the release pipeline.
  Verify jobs run through `nix develop … --command` (checked), no
  publish job runs outside a release-tag pipeline (read, not checked;
  the unstable job is the one exception, as `unstable.yml` is under
  T41), and every `image:` is pinned by digest (checked).
- C6.2: the stricter describe pair is accepted, and an anchored
  `tag_pattern` is required when the repo has `bin-v*` tags.

Forge detection (D4) is parity divergence D10. A second divergence, D11,
covers the describe pair (added by Stage 6).

On GitLab, a tag pushed by hand gets its own message as the release
body, because the `release` job reads `CI_COMMIT_TAG_MESSAGE`. (The source tool's job
meant to fall back to `Release <tag>` when it is empty, but its fallback
never fires: `printf '%s\n'` always writes a newline, so `test -s` is
true. The skeleton's job fixes this in Stage 3.) The source tool's pipeline comment
records that git-cliff never runs in CI and CHANGELOG.md is never
committed: the job runs `release-cli`, not the Nix shell. No other reason
for accepting the trade-off is on record. On GitHub, CI generates the
notes, as T33 requires.

**Rejected: a separate set of GitLab clauses.** The existing clauses say
what is needed once "CI" and "release pipeline" name both forges.

**Rejected: no contract change (register-only, as T37 and T41 were).**
C6.4 says the release workflow "generates the changelog and notes". The
GitLab release job reads them from the tag instead. C6.5 names the
literal `nix develop --command`. More basic: C6.5 names `ci.yml`, which
"never publishes", but `.gitlab-ci.yml` holds the publish jobs. Without a
clause change, a conformant GitLab tool would read as a violation.

### D4 — How `check` picks the forge

**Decision.** `check` audits each forge whose files exist.

- `.github/workflows/` absent and `.gitlab-ci.yml` present: audit GitLab
  only.
- Both present: audit both.
- Neither present: keep today's findings and wording, so the goldens
  hold.

This is parity divergence D10.

**Rejected: read the forge from the `origin` URL.** A repo can have no
remote, or a mirror, and `check` would then audit files that do not
exist. The files are the evidence. A host heuristic also fails for
self-hosted names, as with D1: T39 needs override variables
(`TOOLNAME_FORGE`, `TOOLNAME_FORGE_HOST`) for that case.

## What the comparison found

1. **Most of the source tool's divergence is not GitLab.** The source tool ships two
   binaries. Its unstable gate also watches Ky's `main`. Remove both
   before a file goes into the skeleton.
2. **The source tool is behind the skeleton in places.** Do not copy the source tool's files whole.
   Start from each skeleton file and apply only the GitLab delta.
   - `contrib/release` in the source tool lacks the skeleton's fast-forward check,
     `undo_tag` on a failed push, `pre-commit`, `make race`, `DIST` and
     `web_url`.
   - `publish-unstable` in the source tool does not roll back the published build when
     the push fails. The skeleton deletes the prerelease in that case.
   - The source tool's pipeline runs `make lint` and `make test`. The GitHub skeleton
     runs `pre-commit run --all-files`, `make check` and `make race`.
   - The source tool's unstable test covers the gate only (190 lines). The skeleton's
     test covers much more (415 lines).
3. **The source tool is ahead of the skeleton in places.** Stage 6 brings these into
   both forges.
   - The first release is explicit (`contrib/release v0.0.0`).
   - `git describe` uses
     `--match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*'`. This also
     drops rc tags. It has no `--always`, so an untagged repo stamps
     `dev`. Today `check` flags this form as a C6.2 finding on the source tool.
   - The pipeline caches the Nix store and the Go module cache.
   - `workflow: rules` start no pipeline for `bin-v*` tags. This is
     GitLab only, because GitHub's tag trigger already skips them. Stage
     3 keeps it. The origin tool does not have it: its `workflow: rules` start a
     pipeline for every tag (`if: '$CI_COMMIT_TAG'`), and its `upload`
     and `release` jobs use the same bare `if: '$CI_COMMIT_TAG'`. So a
     `bin-v*` tag starts a pipeline with publish jobs there. Under the
     C6.5 publish-job rule the origin tool does not plainly conform. The Stage 5
     fixture "built from the origin tool's shape" must use the source tool's tag rule,
     `^v\d+\.\d+\.\d+$`, instead.
4. **The real GitLab delta, per file:**

   | File | GitLab delta |
   |---|---|
   | `.gitlab-ci.yml` (replaces three workflows) | `workflow: rules`; a `.nix` base with digest-pinned `nixos/nix`; verify and build stages; tag-only `upload` (Generic Package Registry, `JOB-TOKEN`) and `release` (`release-cli`, `direct_asset_path` links, body from `CI_COMMIT_TAG_MESSAGE`); one `unstable` job behind `TOOLNAME_UNSTABLE=1` with `resource_group` |
   | `scripts/install.sh` | URLs only: `/-/releases/permalink/latest/downloads` and `/-/releases/<tag>/downloads`; comment text |
   | `contrib/release` | `--unstable` calls `glab ci run -b main --variables TOOLNAME_UNSTABLE:1`, with no `--keep` (KEEP is a CI variable); `/-/pipelines` and `/-/releases` URLs |
   | `contrib/publish-unstable` | `GITLAB_CI` and `CI_DEFAULT_BRANCH` guards; `TOOLNAME_UNSTABLE_TOKEN` (project access token) for the push and the prune; upload to package `<tool>-unstable` with `JOB-TOKEN`; prune through the packages API (needs `jq`); install ref `git+https://<host>/<path>?ref=unstable` |
   | `scripts/*_test.go` | GitLab URL shapes and CI variables in the fakes |

5. **The release notes differ by forge.** GitHub's `release.yml`
   regenerates the notes in CI. GitLab's `release` job reads them from
   the annotated tag, which `contrib/release` wrote with the same
   `make release-notes`. C6.4 said the release workflow "generates the
   changelog and notes", so v1.8 lets the notes come from the tag.
6. **`check` would misread a GitLab pipeline.** The C6.5 framing test
   looks for the literal `nix develop --command`. The GitLab jobs run
   `nix develop --profile "$CI_PROJECT_DIR/.nix-profile" --command`,
   which that literal does not match.
7. **A latent bug on both forges.** The skeleton installer's default base
   URL is `https://github.com/procrastivity/toolname`. That string does
   not contain the module placeholder, so `--module` never reaches it. A
   tool made with `--module example.com/x/acme` still points its
   installer at `github.com/procrastivity/acme`. Stage 2 fixes it.
   (corrected in part: see Stage 2 below)
8. **The origin tool has a release-notes bug (found after the plan was written).**
   The origin tool's `cliff.toml` had the legacy unanchored `tag_pattern = "v[0-9]*"`.
   It is a regex, so it also matches the `bin-vX.Y.Z` tags that
   `promote-stable` creates. Every release body of the origin tool from v0.1.1 to v0.1.7
   spanned every earlier release: the tag message of v0.1.N has N+1
   release sections.
   - The fix is the origin tool's commit `9875f59` (branch
     `fix/cliff-tag-pattern-anchor`), merged by MR !19 as `805c911`. It
     was first released in v0.1.8, whose tag message has one section.
   - The owner decided not to repair the published release bodies.
   - The source tool has had the anchored pattern since `3588b23`.
   - T39 noted the mechanism when it added the `bin-` tags. Parity
     divergence D9 kept the legacy pattern as accepted, and the playbook
     flagged it as an advisory item only. That was not enough to catch
     the origin tool.
   - **Decision.** The owner approved a new `check` audit (Stage 5,
     step-38). C6.2 reports the legacy unanchored `tag_pattern` when the
     repo has `bin-v*` tags, on both forges. This reverses D9 in part. When
     the repo has no `bin-v*` tags, the D9 tolerance stays, because there
     is nothing for the pattern to match by mistake. The v1.8 history row
     says plainly that a tool with the bug is the one case that does not
     conform without a change.

## Not in scope

- Toolsmith's own repo stays on GitHub.
- No dual-forge publishing or mirror fan-out (the source tool's decision R8).
- No change to `promote-stable`. It already detects GitHub or GitLab
  (T39).
- No backport into the source tool or the origin tool. This Matter writes backport notes only.

## Where the rest of the plan lives

Stages 2–8 (skeleton split, GitLab overlay, `new --forge`, `check` for
GitLab, reverse backports from the source tool, docs and playbook, dogfood on the
self-hosted instance) live in the wip Matter, not here. Each Stage adds
a section to this file when it forces a choice the contract does not say.
The Stage sections below are in merge order, so Stage 5 comes before
Stage 4.

## Stage 2: how the overlay works

- `assets/_skeleton/` holds the shared files. `assets/_forge/<forge>/`
  holds the whole files that differ by forge. `new` renders the shared
  tree with the overlay laid on top. An overlay file replaces the shared
  file at the same path, or adds a new path.
- Today `assets/_forge/github/` holds: `.github/` (all three workflows),
  `scripts/install.sh`, `contrib/release`, `contrib/publish-unstable`, and
  the two scripts tests that pin GitHub URL shapes and `gh` fakes
  (`release_install_test.go`, `publish_unstable_test.go`). The files moved
  with `git mv` and did not change, so the default output is
  byte-identical.
- `contrib/promote-stable` stays shared because it already detects the
  forge (T39). `contrib/lib/binary-flake.sh`, `binary_flake_test.go`, the
  Makefile, the flake and the README stay shared. README.md lines 12-25
  (curl URLs `https://github.com/OWNER/...` and `github:OWNER/...` flake
  refs) need a GitLab overlay in Stage 3. README.md is a `preserveInPlace`
  file, so an overlay copy follows the same in-place rule. The GitHub
  comments in `flake.nix` and the Makefile are cosmetic.
- The API is `skeletonTree(forge)`. It rejects an unknown forge with
  `validation.unknown-forge` before it reads any asset. Stage 4 passes the
  flag value where `new.go` now passes `defaultForge`.
- The two layers resolve through the asset chain separately. A user
  override of `_skeleton/` does not hide the overlay, and the other way
  round.
- Rejected: one fs.FS that merges the layers. A file's mode and bytes come
  from the layer that owns it, so the merged result is a list of entries,
  each with its source layer.
- The root drift gate compares toolsmith's own files against the shared
  skeleton with the GitHub overlay on top, because toolsmith is a GitHub
  tool.
- Finding 7 was wrong in part. The installer's default base URL
  (`https://github.com/procrastivity/toolname`) already contains the
  module placeholder, so `--module` already reached it. The stale text was
  the header comment, which names `procrastivity/toolname` and became
  `procrastivity/<name>`, not the module's path. Stage 2 adds a
  `procrastivity/toolname` placeholder that becomes the module path
  without its host. The default module gives the same text as before. The
  header comment still says "GitHub release"; the GitLab overlay (Stage 3)
  owns that wording.
- Contract between the layers: every overlay must supply the paths the
  shared Makefile's `SHELLCHECK_FILES` names (`contrib/publish-unstable`,
  `contrib/release`, `scripts/install.sh`) and must define
  `writeExecutable` in its `scripts/release_install_test.go`, which the
  shared `scripts/binary_flake_test.go` calls. Stage 3's parity test will
  assert it.
- Modes are read per layer. Only a layer read from the embedded fallback
  rebuilds the executable bit from the shebang; an overridden layer keeps
  its disk modes.
- `toolsmith manifest`'s asset list moves eight paths from `_skeleton/...`
  to `_forge/github/...`, and `manifest_digest` changes.
- Upgrade note: an override of `_skeleton/` made before Stage 2 that
  customizes `.github/`, `scripts/install.sh`, `contrib/release`,
  `contrib/publish-unstable` or the two scripts tests must move those files
  to `$XDG_CONFIG_HOME/toolsmith/_forge/github/`. Otherwise the shipped
  overlay wins. When `_skeleton` resolves from an override and the overlay
  does not, `new` prints a one-line note to stderr that names the move.

## Stage 3: the GitLab overlay

`assets/_forge/gitlab/` holds seven files: `.gitlab-ci.yml`,
`scripts/install.sh`, `contrib/release`, `contrib/publish-unstable`,
`README.md`, and the two scripts tests. Each GitHub overlay file was the
start, and only the GitLab delta was applied, one line at a time from the source tool
(HEAD `8add08c`). No file of the source tool was copied whole.

`knownForges` now lists `gitlab`. `new` still renders `defaultForge`; the
`--forge` flag is Stage 4.

### Per file: the delta and its source in the source tool

- **`.gitlab-ci.yml`** (the source tool's `.gitlab-ci.yml`; the origin tool's agrees on the lines they
  share). Kept from the source tool: `workflow: rules` (no pipeline for `bin-v*`), the
  release-tag regex `^v\d+\.\d+\.\d+$`, the `.nix` base with the digest-pinned
  `nixos/nix`, the Nix-store and Go-module caches, `GIT_DEPTH: "0"`,
  `CGO_ENABLED: "0"`, the digest-pinned `golang` (upload) and `release-cli`
  images, the tag-only `upload` (Generic Package Registry, `JOB-TOKEN`) and
  `release` (`release-cli`, `direct_asset_path`, body from
  `CI_COMMIT_TAG_MESSAGE`, fallback `Release <tag>`) jobs, and the
  `unstable` job behind `TOOLNAME_UNSTABLE=1` with `resource_group`.
  Changed: one binary (no second binary); one `check` job runs the GitHub gate
  (`pre-commit run --all-files`, `make check`, `make race`) in place of the source tool's
  `lint` and `test`, each line through `nix develop --profile … --command`;
  `nix-build` smoke-tests `./result/bin/toolname version`; `cross-compile`
  stages `toolname-install.sh` and writes SHA256SUMS over the two named
  binaries (the installer stays outside the sums, as in the source tool and the origin tool).
  Dropped: the `ky`-specific comments. Not added: a `CHANGELOG.md` asset.
  GitHub attaches one, but on GitLab the notes come from the tag (finding
  5) and git-cliff never runs in CI; adding it is a separate decision.
- **`scripts/install.sh`** (the source tool's `scripts/install.sh`, commit `db8be49`). Only
  the two `download_url` lines (`/-/releases/<tag>/downloads` and
  `/-/releases/permalink/latest/downloads`) and the header comment differ
  from the GitHub copy. The default base URL line is still the module
  placeholder spelling (`https://github.com/procrastivity/toolname`), which
  `new` turns into `https://<module>`. A comment says so, because the literal
  is odd to read in a GitLab file.
- **`contrib/release`** (the source tool's `contrib/release`, commits `09be7b2`, `367e849`).
  `--unstable` and `--force-unstable` run
  `glab ci run -b main --variables TOOLNAME_UNSTABLE:1`, with
  `--variables TOOLNAME_UNSTABLE_FORCE:1` for force; the pipeline and
  release URLs are `/-/pipelines` and `/-/releases/<tag>`. Everything else
  (fast-forward check, `undo_tag`, pre-commit, `make race`, `DIST`,
  `web_url`, `v[0-9]*` describe) is the GitHub driver's. Not taken from the source tool:
  its explicit-first-release rule and its stricter describe pair, which
  are Stage 6, for both forges.
- **`contrib/publish-unstable`** (the source tool's `contrib/publish-unstable`, commit
  `1a6ee83`). Guards: `GITLAB_CI`, `CI_DEFAULT_BRANCH` (also required to be
  non-empty; the source tool passed when both were empty), the CI variables the script
  reads, and `TOOLNAME_UNSTABLE_TOKEN`. The token (a project access token,
  Maintainer, `write_repository` and `api`) does the push, the rollback and
  the prune. `JOB-TOKEN` does the uploads, because a job token cannot
  delete a package. Upload goes to package `<tool>-unstable`, version
  `unstable-<UTC yyyymmddHHMM>-<sha7>` (the source tool had no prefix; the prefix lets the
  prune and the shared `PKG` line match the GitHub copy). The install ref is
  `git+https://<host>/<path>?ref=unstable`. The prune goes through the
  packages API and `jq`, which the flake's dev shell has. Dropped: the Ky
  fetch, the `go.mod` rewrite and restore, the second binary, and
  `ky <sha>` in `SOURCE`. Kept: the marked gate block, so a tool can widen
  it.
- **`README.md`**: the install block only (lines 12 to 25 of the shared
  README). The curl line uses `/-/releases/permalink/latest/downloads/`;
  the Nix refs are `git+https://<module>?ref=stable`,
  `?ref=refs/tags/bin-vX.Y.Z` (the spelling `promote-stable` uses) and
  `?ref=unstable`. The module placeholder spelling makes `new` fill in the
  module. A `preserveInPlace` file, so in-place mode keeps an existing
  README, as for GitHub.
- **Scripts tests**: the GitHub tests with GitLab URL shapes, CI variables
  and a fake `curl` that plays the registry and the packages API (the
  GitHub tests fake `gh`). Two installer cases add a project in a subgroup.
  New cases for what GitHub has no equivalent of: the guards, the
  existing-version refusal, a partial upload, and a dry run that reads the
  host and path from `TOOLNAME_FORGE_HOST` and `TOOLNAME_REPO_PATH`.
  `release_install_test.go` defines `writeExecutable`, as the layer
  contract requires.

### `--keep` on GitLab

`contrib/release --unstable --keep N` works as on GitHub. It passes
`--variables TOOLNAME_UNSTABLE_KEEP:N`, which the pipeline hands to the job
as an environment variable, and `publish-unstable` already reads
`TOOLNAME_UNSTABLE_KEEP`. A pipeline schedule can set the same variable. A
blank value means 10. The plan said "no `--keep`"; this keeps parity at no
cost.

### The rollback

When the push of `unstable` fails (or anything after the first upload
fails), the script's exit trap deletes the package version this run
uploaded. It looks the version up by name and version through the packages
API, and deletes it with the project token. It does not run when the
branch on origin already names the new commit (a lost reply). The version
is marked as ours before the first upload, so a partial upload is cleaned
up too, and a version that already exists is refused before any upload, so
the script never deletes a version it did not create. The prune runs after
the push, so a failed push prunes nothing.

### The parity tests (`internal/verbs/new/overlay_parity_test.go`)

- Both `publish-unstable` copies must agree, as code (comment-only lines
  and blank lines are ignored), in six regions found by anchor lines that
  both copies already have, so no marker went into the GitHub copy: the
  preamble and project names, the argument parsing and tool check, the
  source and change gate, the nixpkgs pin and build, the render and flake
  check (one normalized line: the install ref's scheme), and the commit.
  Each region also has a minimum size, so a moved anchor cannot empty it.
- The two `install.sh` copies differ only in comments and the two
  `download_url` lines.
- The two README copies differ only inside the install block.
- Both overlays supply the layer-contract paths, and each defines
  `writeExecutable`.
- The GitLab tree renders for a hyphenated name in a subgroup module with no
  placeholder left, and its pipeline passes the v1.8 audits as Stage 5 will
  write them (`CGO_ENABLED`, `make` framing, image digests, tag-only
  publish jobs, named assets).

## Stage 5: how `check` audits GitLab

Stage 5 implements D4 and the step-38 audit in
`internal/verbs/check/audit.go`.

- **Forge detection.** The GitHub audit runs unless `.gitlab-ci.yml`
  exists and `.github/workflows/` does not. The GitLab audit runs when
  `.gitlab-ci.yml` exists. So a GitLab-only tree gets none of the "no
  `.github/workflows/ci.yml`" findings, both files give both audits (GitHub
  findings first), and a tree with neither keeps today's findings.
- **C1.1.** `CGO_ENABLED=0` (or `CGO_ENABLED: "0"`) anywhere in
  `.gitlab-ci.yml`, the same pattern as the GitHub CI file, or a
  `variables:` mapping (top level or in a job) whose `CGO_ENABLED` is `0`
  or `{value: "0"}`.
- **C6.5 framing.** The YAML is parsed, and the test is per shell line,
  not per job. The decoded values of `script`, `before_script` and
  `after_script` (a scalar, or a sequence of scalars, in any mapping;
  aliases followed, `!reference` items skipped, merge keys work because
  the template mapping is walked where it is defined) are split into
  lines after `\` + newline continuations are joined. Every line that
  runs `make` in command position (first on the line, or after `;`, `&`,
  `|`, `(`, `then`, `do` or `else`) must be a `nix develop … --command`
  line, with any flags between `develop` and `--command`, so
  `nix develop --profile "$CI_PROJECT_DIR/.nix-profile" --command make lint`
  passes. A line that starts with that framing is accepted whole: what
  follows runs in the dev shell, so `nix develop --command bash -c 'cd x
  && make y'` passes. The cost is that
  `nix develop --command true && make y` also passes. The file must frame
  at least one command this way. There is no job model: `extends` and
  `!reference` stay unresolved. `nix build` lines are not framed (as on
  GitHub). A reported line is the decoded line, without its `- `. The source tool and
  the origin tool both pass.
- **C6.5 images.** Every `image:` key is read, as a scalar or as a mapping
  whose `name:` is the reference; either may be an alias. It must contain
  `@sha256:` and 64 hex digits. `services:` images are not read.
- **Invalid YAML.** The framing and image audits report one finding
  (`.gitlab-ci.yml is not valid YAML; framing and image pins not
  checked`) and nothing else. C1.1 falls back to the line pattern.
- **Not audited.** The publish-job rule is read, not checked, so no
  `rules:` text is inspected. The origin tool's bare `if: '$CI_COMMIT_TAG'` therefore
  passes `check` (finding 3 stands). The corpus fixture `gitlab` uses the source tool's
  tag rule instead.
- **Tags for the C6.2 legacy-pattern audit.** `git -C <dir> tag --list
  'bin-v*'`, run in the checked directory. A non-git directory, a missing
  `git`, or no tags all read as "no `bin-v*` tags" and give no finding. The
  tags are read from whatever git repo contains the directory, as the
  C6.3 check already does. Only the exact legacy line `tag_pattern =
  "v[0-9]*"` is reported; the finding says the pattern also matches the
  repo's `bin-v` tags, that release notes then span every earlier release,
  and names the fix. This is independent of the forge.
- **Goldens.** The `gitlab` corpus fixture is a real tree (with `dot-`
  names, as the others). The tag cases are probes that run `git init` and
  tag at test time. The parity doc needs no change: D9 and D10 already
  say what is built.

## Stage 3 review fixes

Applied after the Stage 3 review, as new commits.

- **Empty tag message.** The source tool's fallback `printf '%s\n' "$CI_COMMIT_TAG_MESSAGE"
  > RELEASE_NOTES.md` followed by `test -s` never fires, because `printf`
  writes a newline. The skeleton's `release` job tests the variable with
  `[ -n … ]` and writes `Release <tag>` itself. D3 and T42 now say the
  fallback is the skeleton's, and that the source tool's is broken. The source tool keeps its bug
  (no backport here).
- **Prune has no `KEEP` limit.** The GitHub prune lists up to 1000 releases;
  the GitLab one first read one page of 100, so a `KEEP` of 100 or more
  never pruned. It now reads `&page=N` until a short page and slices the
  whole newest-first list. A page cap of 100 stops a server that ignores
  `page=`.
- **Server port.** `REPO_PATH` and the push URL use `CI_SERVER_FQDN`
  (GitLab 16.10 and later, includes the port) and fall back to
  `CI_SERVER_HOST`. A dry run keeps the port of an https origin (the web
  port) and drops the port of an ssh origin (the ssh port is not the web
  port).
- **Lost reply.** Tested for the GitLab copy: a fake `git` does the real
  push, then exits 128. The branch exists, nothing is deleted, and the
  output says it keeps the package version. The GitHub copy has the same
  branch, but a GitHub test would change the GitHub overlay's test file, and
  so the default output. It was left alone.
- **Parity regions.** Added the region from `trap cleanup EXIT` through
  `mkdir "$WORK/flake"`, and a presence check for the
  `git status --porcelain --untracked-files=no` guard in both copies. The
  guard sits in each copy's own "where this runs" block, so it is not a
  region.
- **Pipeline.** `interruptible: true` on the verify and build jobs (mirrors
  GitHub's `cancel-in-progress`; it takes effect when the project has
  "auto-cancel redundant pipelines" on), and `timeout: 60m` on `unstable`
  (mirrors `timeout-minutes: 60`).
- **pre-commit cache.** `PRE_COMMIT_HOME` is
  `$CI_PROJECT_DIR/.pre-commit-cache`, with a cache entry keyed on
  `.pre-commit-config.yaml`. A GitLab cache path must be inside the
  checkout. The directory is untracked and `pre-commit run --all-files`
  walks only tracked files, so it is never scanned or committed, and
  `.gitignore` needs no change (the GitHub output is unaffected). It sits in
  the `.nix` cache list, so every job restores it; only `check` fills it.
- **release-cli is deprecated.** GitLab now prefers the `glab`-based release
  handling over `release-cli`. The digest pin keeps the image working. A
  later bump to `registry.gitlab.com/gitlab-org/cli@sha256:…` (with the
  matching `release:` syntax) is deferred.

## Stage 4: `new --forge`

`toolsmith new` takes `--forge github|gitlab` (default `github`), per D1.
The value goes to `skeletonTree`, which lays the matching overlay on the
shared skeleton. With the default, the output is byte-identical to the
output before the flag existed: the default and custom-module trees, the
checklist, and the `--json` payload were rendered with the pre-change and
post-change binaries and compared with `diff -r`.

### Validation (`validateForge`, runs before any filesystem check)

| Case | Code | Exit |
|---|---|---|
| `--forge` not in `knownForges` | `validation.unknown-forge` | 1 |
| `--forge gitlab`, no `--module` | `validation.forge-module-required` | 1 |
| `--forge gitlab`, module host is `github.com` (any case) | `validation.forge-module-host` | 1 |
| `--forge gitlab`, module has a scheme, an empty host, no namespace (`host/project`), or an empty path segment | `validation.forge-module-path` | 1 |

- GitLab has no default module: the repository web URL is
  `https://<module>`, and an invented host would ship a wrong installer
  URL. The module must be `<host>/<group>[/<subgroup>...]/<project>`;
  a GitLab project always lives in a namespace, so two path segments is the
  minimum. The last segment is not required to equal the tool name.
- `--forge github` accepts any module, as before (the `custom-module`
  golden uses `example.com/x/acme`).
- The codes are `validation.*`, so they exit 1 and print the usual
  `{"error":{"code":...,"message":...}}` on stderr under `--json`. Each
  refusal writes nothing.
- Forge checks run before the name and target checks, because they read no
  filesystem state.
- `--json` success adds `"forge":"gitlab"` for GitLab only (`omitempty`), so
  the GitHub payload keeps its shape. `manifest --json` lists the flag
  (derived live from Cobra); the frozen `check` corpus fixture was not
  touched.

### The GitLab checklist

The numbered steps are unchanged. A GitLab tool gets one extra block after
them (after step 9 in in-place mode): the one-time project setup (public
releases and package registry for anonymous installs; protected refs (tags
`v*` and `bin-v*`; branches `unstable` and `stable`, push Maintainers, merge
no one, no force push, per the source tool's tooling doc; `unstable` and `stable` are
branches, not tags); the minimum role for pipeline variables (the
`no_one_allowed` default came in GitLab 17.7 for new projects in new
namespaces on GitLab.com, self-managed instances set their own default
(Developer on 19.5.3-ee, see Stage 8); schedule, manual-run and API
variables are all pipeline variables, so the schedule fails too); the
`<TOOL>_UNSTABLE_TOKEN` project access token, masked and protected; the
`<TOOL>_UNSTABLE=1` pipeline schedule; the explicit `contrib/release v0.0.0`
first release). It points to `toolsmith doc playbook/release-and-hygiene.md`
for detail, which Stage 7 writes. The override note on stderr now names the
forge in use.

### Tests

New goldens `gitlab` and `gitlab-hyphenated` (subgroup module) check the
tree against a model built from the GitLab overlay and the checklist bytes.
`TestGoldenNewCLI` has one case per refusal, and `TestNewJSON_GitLab`
pins the JSON payload. Existing goldens did not change.

### Review fixes (module checks and checklist)

- `validation.forge-module-path` now also refuses what Go rejects as a
  module path, because the generated tool would fail `go build`: the host
  must match `^[a-z0-9.-]+$` and contain a dot (an uppercase host is
  refused, not lowercased, so `go.mod` and the web URL agree); each path
  segment must match `^[A-Za-z0-9._~-]+$`; a final segment ending in `.git`
  is refused (the web URL would be wrong). A port (`host:8443/...`) is
  refused with its own sentence: a Go module path cannot carry a port, so
  use the port-less host as the module and edit the installer base URL.
  `publish-unstable` keeps the port through `CI_SERVER_FQDN`, and
  `promote-stable` has the `FORGE_HOST` override.
- A `/vN` major-version suffix on the module is unsupported with
  `--forge gitlab`: the web URL `https://<module>` would be wrong.
- `www.github.com` (any `*.github.com`) is refused like `github.com`.
- The checklist gained item g (a Linux runner with the Docker executor).
- Stage 7 must add the GitLab setup section that the checklist's playbook
  pointer names.
- Stage 7 item: the shared `flake.nix` has a comment that reads wrong in a
  GitLab tool; fixing it changes GitHub output, so it was not touched here.
- The GitLab installer comment above the default base URL was reworded so
  it reads correctly after substitution.

## Stage 6: reverse backports from the source tool, both forges

Three items from the source tool now ship in both overlays and in toolsmith's own root files
(the drift gate compares them with the skeleton plus the GitHub overlay).
Shared-region changes are identical in both forges' copies, so the Stage 3
parity tests still pass.

### The explicit first release

`contrib/release --major`, `--minor` or `--patch` refuse when no release
tag exists. The message is the source tool's: `no release tag exists yet; cut the first
one explicitly: contrib/release v0.0.0`. The usage text says the same
(the source tool's `09be7b2`). The check sits in the bump branch only, so the explicit
`vX.Y.Z` form still cuts a first release.

T33's flow still works: a local, unpushed `v0.0.0` baseline is a release
tag for `git describe`, so `--patch` cuts `v0.0.1` and pushes only that
tag. New tests (`scripts/release_test.go`, both overlays and toolsmith's
own) run the real script against a real git repo with a local bare origin
and fake gate tools: the refusal for each bump flag (with a milestone tag,
an rc tag and a `bin-` tag present, none of which count), the usage text,
the explicit first release, the baseline-then-`--patch` flow (origin gets
only `v0.0.1`) and rc/`bin-` tags being ignored when bumping.

### The strict describe pair

Every `git describe` that picks the version or the latest tag takes
`--match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*'` and no
`--always` (the source tool's `9d41d5a`): the shared Makefile, both `contrib/release`
copies, and both `contrib/publish-unstable` copies. The shared
`contrib/promote-stable` runs no `git describe`; only its comment about
the `bin-` tags named the old glob, and that is updated. The skeleton and
GitLab READMEs say the same. Each file keeps its comment on why `--match`
matters. The Makefile comment now also says what the pair drops and why
there is no `--always`.

- The `dev` fallback: the Makefile and `publish-unstable` end in
  `2>/dev/null || echo dev`, and `contrib/release` keeps its empty-string
  sentinel. An untagged repo now stamps `dev`, where the shared Makefile
  stamped a bare sha. (`publish-unstable` always had the `|| echo dev`,
  which `--always` made unreachable.) Its release-package name still
  carries the commit sha, so a build stays traceable.
- No script parses the describe output beyond `contrib/release`'s
  `CURRENT`. With rc and `bin-` tags excluded, `CURRENT` is the newest
  plain `vX.Y.Z`, which is what a bump should count from.
- The pair differs from cliff's regex only for extra dot segments
  (`v1.2.3.4`), which `contrib/release` never cuts.
- The tag filter in `release.yml` is now `tags: ['v[0-9]+.[0-9]+.[0-9]+']`
  (a filter `+` is one or more of the preceding character, `.` is
  literal). With the old `v[0-9]*`, a hand-pushed `v1.2.3-rc1` would
  publish a release whose binaries stamp `v1.2.2-N-g<sha>`, because the
  pair excludes rc tags. The GitLab release-tag regex was already
  `^v\d+\.\d+\.\d+$`. The playbook lists the old filter as an audit item.

### `check` C6.2 (D11)

`check` accepts the strict pair beside the legacy `--match 'v[0-9]*'`. It
needs both parts (the glob alone still matches rc tags), in either order,
anywhere in the Makefile. `--always` with either form is accepted: it
changes what an untagged repo stamps, and C6.2 guards the namespace. The
playbook names the untagged-stamp change as an advisory item. The finding
text names both forms. CONTRACT.md v1.8 C6.2 already described the pair,
so the contract text did not change. D11 is in
`engineering/implementation/binary-parity-divergences.md`. `toolsmith check` on the source tool no longer
reports C6.2.

Rejected: accept the glob without the exclude. It lets `v1.2.3-rc1`
become the stamp. Rejected: require `--always` to be absent. A tool with
the pair and `--always` is inside the namespace; failing it would hold back
adoption for no gain in C6.2's terms.

### CI caches on GitHub

GitLab already has the source tool's caches from Stage 3: `.nix-cache/` keyed on
`flake.lock`, `.go-mod-cache/` keyed on `go.sum`, and a pre-commit cache.
That is confirmed, and unchanged.

For GitHub, `ci.yml` gets two caches, both SHA-pinned:

- **Nix store:** `nix-community/cache-nix-action` v7.0.2
  (`7df957e333c1e5da7721f60227dbba6d06080569`). One entry, saved by
  the `check` job only and keyed on `flake.nix` and `flake.lock`, with a
  prefix fallback so a lock bump starts from the previous store. The
  `nix-build` job and the cross-compile legs restore it and never save,
  so they do not race on one key and the 10 GB quota holds one store, not
  three. (`nix-build` builds the package, not the dev shell, so it reuses
  only the shared toolchain paths; the rest it builds as before.)
  `gc-max-store-size-linux: 5G` trims only an overgrown store.
  `continue-on-error: true`, so a cache problem cannot fail a job whose
  real work passed (the same reason as `diagnostic-endpoint: ""`). A bad
  restore still stops the job; see below.
- **Go:** `actions/cache/restore` and `actions/cache/save` v6.1.0
  (`55cc8345863c7cc4c66a329aec7e433d2d1c52a9`) for `~/.cache/go-build` and
  `~/go/pkg/mod`, keyed on `go.sum`, in the `check` job and each
  `cross-compile` leg. The build cache saves compilation time, and the
  module cache saves downloads: the skeleton no longer commits `vendor/`
  (T44 supersedes T36). Restore and
  save are separate steps, so a pull request can restore and not save.

**On GitHub only `ci.yml` caches. `release.yml` and `unstable.yml` use no
cache** (not restore-only), and say so in a comment. GitLab is a recorded
exception: see the end of this section.

- **Why.** GitHub scopes caches by ref: a pull request's caches are
  scoped to its ref and cannot reach `main` or a tag, but any run can
  restore the default branch's caches. So a restore on a tag run or an
  unstable run cannot see a poisoned PR cache. The remaining risk is what
  `main` itself saved, and the integrity of what is restored: both
  `cache-nix-action` and `actions/cache` restore bytes that nothing
  verifies (no signature check on restored store paths; Go trusts its
  build cache). `release.yml` and `unstable.yml` publish the binaries that
  users run, so they should rebuild from locked inputs. A cold run costs
  minutes, once per tag or per day of change.
- **Pull requests restore and never save.** `save` is on only for pushes
  to `main`. A PR's cache cannot reach `main`, but it would take space in
  the shared 10 GB quota and evict `main`'s entries.
- **Rejected: restore-only in `release.yml`.** It trusts everything that
  `main` ever saved, for a saving of a few minutes on a rare job.
- **Rejected: `DeterminateSystems/magic-nix-cache-action` (v15).** It is
  maintained and zero-config, but it has no restore-only switch (it also
  writes from pull requests, scoped to the PR), its `use-flakehub` default
  is on, it caches only paths built in the job (not those fetched from
  cache.nixos.org, which is most of this dev shell), and it fetches its
  daemon binary at run time from a branch (`source-branch: main`), which
  the SHA pin does not cover.
- **Rejected: `cache` in the Nix installer action.** The action used
  here has none.
- **Rejected: Cachix, FlakeHub Cache.** An external service with a token
  per tool.
- **Rejected: plain `actions/cache` on `/nix`.** The store is root-owned
  and its database is SQLite in WAL mode; `cache-nix-action` exists to do
  this correctly.
- **Failed live, then fixed.** The first push to `main` saved a Nix entry
  with no error. Every later restore failed. Tar printed about 295,000
  errors ("Cannot hard link to .../nix/store/.links/..."), and Nix then
  stopped with `path '.../flake.nix' does not exist`.
- **Cause.** The installer sets `auto-optimise-store = true` on Linux.
  Nix optimised the saved store, so the archive holds its files as hard
  links into `.links/`. Nix creates an empty `/nix/store/.links` on every
  fresh runner. On restore, `cache-nix-action` excludes every path that
  is already in `/nix/store`, dotfiles included. It skips `.links`, so
  the link targets are missing
  (nix-community/cache-nix-action#170).
- **The action hides the failure.** It catches the tar error, logs
  `Failed to restore` as a warning, and ends as a success. The `hit`
  output is `true` and `restored-key` is empty. `continue-on-error` is not
  the reason the step stays green. A bad entry stays until someone deletes
  it. After a lock change, the new key falls back to it by prefix, the
  restore fails, and the job stops. The job then skips the save, so
  nothing replaces the entry.
- **Fix.** Four parts, in `ci.yml` and the skeleton's `ci.yml`:
  - The installer gets `extra-conf: auto-optimise-store = false`. Nix
    reads it from `nix.custom.conf`, which `nix.conf` includes last.
  - A step before the cache action runs `nix config show
    auto-optimise-store`. If it does not print `false`, the job warns
    and skips the cache. The step reads the setting Nix uses, because
    `nix.conf` still says `true`.
  - The key prefix is `nix-v2-`, so no entry from an optimised store can
    match.
  - A step after the cache action stops the job with an error when
    `hit` is `true` and `restored-key` is empty. After an exact hit
    (`hit-primary-key`), it names the key for `gh cache delete`. After a
    prefix hit, it says to list `nix-v2-` entries with `gh cache list
    --key` and delete the newest. It does not try to recover: the Nix
    binaries live in the store, so a bad restore cannot be undone
    in the job.
- **Compatibility.** `cache-nix-action` lists
  `nixbuild/nix-quick-install-action`, `cachix/install-nix-action` and
  `determinate-nix-action` as compatible installers. It does not list
  `DeterminateSystems/nix-installer-action`, which these workflows use
  with `determinate: false`. nix-community/cache-nix-action#337 reports
  that the sibling `NixOS/nix-installer-action` works. If the cache still
  misbehaves, remove the step. The Go cache is independent.
- Not added: a pre-commit cache on GitHub (GitLab has one). A later change.
- **GitLab exception.** The GitLab `cross-compile` and `unstable` jobs
  extend `.nix`, which restores and saves `.nix-cache/` (with
  `require-sigs = false`) and `.go-mod-cache/`. Stage 3 kept the source tool's design and
  this Stage does not change the pipeline. The no-cache rule is GitHub's.
  What protects the GitLab publish jobs is GitLab's separate caches for
  protected refs (on by default): a tag or `main` pipeline reads only a
  cache that protected refs wrote, so a branch pipeline cannot poison it,
  provided `v*` tags and `main` are protected. The Stage 4 checklist (item
  b, now item d) tells the user to protect them.

### Playbook

`assets/playbook/release-and-hygiene.md` names each change in "Auditing an
existing tool's release kit": the explicit first release, the strict
describe pair (with `--always` noted as accepted by `check`), and the CI
caches (with the rule that a publishing workflow takes none on GitHub, and the
GitLab exception). The version
section shows the new Makefile line.


## Stage 7: docs and playbook

What the docs now cover:

- `assets/playbook/release-and-hygiene.md`: "The release path on GitLab"
  (refs that start a pipeline, the jobs, the release driver, the release
  pipeline, the notes from the tag, the stable track, `release-cli`);
  "Unstable track on GitLab" (replaces the old "GitHub only, port by hand"
  paragraph); "One-time GitLab setup" (steps a to h, the same as the `new`
  checklist in the same order, plus auto-cancel and network-isolated
  runners); "Self-hosted GitLab" (`GOPRIVATE`, the `git+https` Nix refs, a
  port in the URL). The notes, installer, Nix and "CI never publishes"
  sections name the GitLab difference. The first-release section and the
  audit list name it too.
- `assets/playbook/bootstrap.md`, `intake.md`, `migrate.md` and
  `README.md` name `--forge github|gitlab` and the `--module` rule. The
  intake sheet has a `Forge` line.
- Backport notes for the source tool and the origin tool: what each tool
  would adopt from the skeleton, file by file. The known history of the
  origin tool's v0.1.1 to v0.1.7 release bodies is recorded there as
  history, not as work. The notes are kept in those private tools, not in
  this repository.
- The shared `flake.nix` comment (`nix build github:OWNER/<tool>/v0.1.0`)
  now names both forms of a tag ref. This changes GitHub output by comment
  lines only, and toolsmith's root `flake.nix` carries the same text, as
  the drift gate requires.

Choices and corrections:

- Review fixes after Stage 7 (the Opus review). The setup is now in
  dependency order: runner, project (created at `https://<module>`, added
  as `origin`, `main` pushed), visibility, protected refs, the pipeline
  variables role, the token, the schedule, the first release. `new` sets no
  remote, so the project step was missing. The checklist letters moved from
  a to g to a to h, and the Stage 4 text above that says "item g" is
  history.
- Visibility is "public", not "public releases or a registry that lets
  anyone pull". Every Nix install clones the repository through
  `git+https`, and `promote-stable` and `publish-unstable` fetch without a
  token, so a private or internal project makes `promote-stable` wait and
  fail and `publish-unstable` fail closed. Step c also says to check that
  CI/CD, Releases and Package registry are on.
- The checklist and the playbook name `main` in the protected-refs step: the
  protected `<TOOL>_UNSTABLE_TOKEN` reaches only protected refs, and the
  `unstable` job runs on `main`.
- A manual unstable run needs `glab` and one `glab auth login --hostname
  <host>`. `glab` is not in the dev shell. The schedule step says so.
- `promote-stable` misparsed an https origin with a port or with userinfo:
  the https branch read `https` as the host. Stage 7 fixes the regex in the
  shared skeleton script and the root copy
  (`^https://([^/@]+@)?([^/:]+)(:[0-9]+)?/(.+)$`): the port stays, the
  userinfo goes. `TestPromoteStableOriginParse`
  (`scripts/binary_flake_test.go`, shared) runs the parse block for https,
  https with a port, `user@`, `oauth2:tok@`, ssh and scp origins. An ssh
  origin with a port still loses the port, because the ssh port is not the
  web port, so it needs `<TOOL>_FORGE_HOST=<host>:<port>`. This corrects the
  Stage 7 first draft, which asked for both overrides.
- `GOPRIVATE` matters only for a `go install` or `go get` of the tool, and
  for fetching a dependency on another private module. Under T44, source
  builds fetch modules and `flake.nix` pins `vendorHash`; `make deps`
  updates the pin automatically. A private dependency needs a recorded
  vendoring exception, because Nix's fixed-output fetch cannot download
  it. Installs through curl or the prebuilt-binary flakes fetch no modules.

Deliberately left out:

- No change to any pipeline. Stage 7 writes docs, plus the one `flake.nix`
  comment and the `promote-stable` https-origin fix and its test (below).
- No change to the source tool or the origin tool. The backport notes list work for their own
  sessions.
- No repair of the origin tool's published v0.1.1 to v0.1.7 bodies (the owner's
  decision).
- No GitLab text about a `CHANGELOG.md` asset: the GitLab release attaches
  none (Stage 3).
- The GitLab UI labels were checked against docs.gitlab.com: "Minimum
  role to use pipeline variables" is under Settings, CI/CD, Variables, and
  "Auto-cancel redundant pipelines" is under Settings, CI/CD, General
  pipelines. The self-managed default for the first varies by instance. Stage 8
  found Developer; see Stage 8.

## Release-to-unstable handoff

After a successful release, both forges request a full unstable build of
current default-branch HEAD. They keep the change gate and separate
generated histories; copying `stable` would lose `SOURCE` and mix the
stable release URLs with unstable assets. Schedule and manual starts,
including `contrib/release --unstable`, remain available.

GitHub uses `workflow_run` for the completed `Release` workflow, with a
success condition and the existing default-branch guard. It needs no
dispatch from `release.yml`, no `actions: write`, and no checkout of the
release tag. Failed and canceled releases do not run the unstable job.

GitLab uses an ordinary tag-only `unstable-after-release` job with
`needs: [release]` and `allow_failure: true`. It calls
`POST projects/:id/trigger/pipeline` with `CI_JOB_TOKEN`, the default branch
ref and only `TOOLNAME_UNSTABLE=1`. The resulting source is `pipeline`,
accepted only behind the unstable flag and default-branch guards. The job
does not wait for the build and forwards no global variables. The tag
pusher must meet `ci_pipeline_variables_minimum_override_role`.

The original same-project `trigger:project` proposal passed lint and dry
runs but failed live in two releases of a private GitLab tool with
`invalid_bridge_trigger`. GitLab rejects same-project bridge pipelines;
child pipelines keep the parent's ref. The job-token trigger API is the
corrected approach for another ref in the same project, without a stored
trigger token. After the first real release, inspect the handoff job's
status, not only the overall pipeline: an allowed failure is a warning.
Local tests execute the trigger command with a fake curl, including API
failure, but do not establish that a production release handoff succeeded.

## Stage 8: dogfood

The run is recorded in `evidence/2026-12-10-gitlab-forge-dogfood.md`: a
public scratch project on a self-hosted GitLab instance (GitLab 19.5.3-ee), the first
release, `promote-stable`, one unstable build, and curl and Nix installs.
These choices came out of it.

- **Two skeleton test fixes.** Both tests failed in a GitLab job, not on a
  developer machine.
  - The GitLab `publish_unstable_test.go` now drops `CI_*` and `GITLAB_CI`
    from the inherited environment. A job exports the real
    `CI_SERVER_FQDN` and `CI_PROJECT_PATH`, which the script prefers over
    the fixture's values.
  - `asset_unix_test.go` runs its child as uid 65534 when the suite runs as
    root. The job's `/tmp/nix-shell.*` directory is mode 0700, so the child
    could not start. A new `allowTraversal` helper adds o+x to the private
    ancestors of the test directory. It keeps the shared
    `installedTestCommand` unchanged. The trade-off: it changes the mode of
    directories outside the test while the test runs. LIFO cleanup restores
    them, but a killed process does not. The alternative, which the origin tool took, is
    a `/tmp` prefix when root (that tool's own feedback, item 2).
- **Observed instance defaults.** The minimum role for pipeline variables
  was Developer on this self-managed instance, not Maintainer. `main` was
  protected only when the first push created it; an empty project had no
  protected branch.
- **Checklist changes.** Item b now says to run `make deps` and commit the
  updated files (the first `nix-build` needs a pinned `vendorHash`, T44)
  and that the commit needs
  a git identity. Item d says `main` is protected when the first push
  creates it. The playbook says the same.
- **Open doc items.** A token request with `glab api -f 'scopes[]=...'`
  returned a bare HTTP 400; a JSON body with `--input -` worked. During the
  wait of about 5.5 minutes in `promote-stable`, nothing reports the state
  of the tag pipeline.
