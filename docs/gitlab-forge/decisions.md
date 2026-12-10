# `gitlab-forge` — decisions this Matter made

The goal: `toolsmith new --forge gitlab` makes a tool whose CI, release,
installer, stable track and unstable track work on a self-hosted GitLab
with no hand port. `toolsmith check` audits a GitLab tool as fully as a
GitHub tool. The GitHub path does not change. Toolsmith's own repo stays
on GitHub.

**Status: D1–D4 accepted 2026-12-09. The owner approved the v1.8
contract text and T42 on 2026-12-09 (step-37).** The contract text (CONTRACT.md v1.8) and decision
T42 (DECISIONS.md) carry the design. Later Stages implement it and add
their own sections here.

## Sources

- **xy** (`gitlab.xes-mad.com/bsimensen/xy`, HEAD `8add08c`). It is the
  primary source. It has the newest GitLab pipeline and the only GitLab
  unstable track.
  - `.gitlab-ci.yml`: `f6b9426` (first pipeline), `1a6ee83` (unstable
    job), `d623698` (let `glab ci run` start the unstable job).
  - `contrib/release`: `09be7b2` (port), `8b85954` (SIGPIPE), `367e849`
    (`--unstable` and `--force-unstable`).
  - `contrib/publish-unstable`: `1a6ee83`.
  - `scripts/install.sh`: `db8be49` (ship it as a release asset),
    `d05375a` (hardening).
  - `docs/tooling.md`, "Unstable track": `1a6ee83`.
  - `docs/xy-gitlab-release/HANDOFF.md`, decisions R1–R9 (`60e871e`).
    R1 sets the module path to the repository host path. R7 follows
    xmr's `bin-vX.Y.Z` tag plus `stable` branch. R8 forbids a GitHub
    mirror or fan-out.
  - `9d41d5a`: the stricter `git describe` pair in the Makefile
    (`contrib/release` had it from `09be7b2`). The anchored
    `tag_pattern` dates from `3588b23`.
- **xmr** (`gitlab.xes-mad.com/bsimensen/xmr`, HEAD `524f500` on main,
  the comparison snapshot; it predates the cliff fix below). It is the
  secondary source: the reference project that xy ported from.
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
repository web URL is `https://<module>` (xy R1 uses this shape).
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
is reserved for the describe pair. Stage 6 adds D11, when it implements
the pair.

On GitLab, a tag pushed by hand gets its own message as the release
body, because the `release` job reads `CI_COMMIT_TAG_MESSAGE` (xy's job
falls back to `Release <tag>` when it is empty). xy's pipeline comment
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

1. **Most of xy's divergence is not GitLab.** xy ships two binaries
   (`xy`, `xyl`). Its unstable gate also watches Ky's `main`. Remove both
   before a file goes into the skeleton.
2. **xy is behind the skeleton in places.** Do not copy xy files whole.
   Start from each skeleton file and apply only the GitLab delta.
   - `contrib/release` in xy lacks the skeleton's fast-forward check,
     `undo_tag` on a failed push, `pre-commit`, `make race`, `DIST` and
     `web_url`.
   - `publish-unstable` in xy does not roll back the published build when
     the push fails. The skeleton deletes the prerelease in that case.
   - xy's pipeline runs `make lint` and `make test`. The GitHub skeleton
     runs `pre-commit run --all-files`, `make check` and `make race`.
   - xy's unstable test covers the gate only (190 lines). The skeleton's
     test covers much more (415 lines).
3. **xy is ahead of the skeleton in places.** Stage 6 brings these into
   both forges.
   - The first release is explicit (`contrib/release v0.0.0`).
   - `git describe` uses
     `--match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*'`. This also
     drops rc tags. It has no `--always`, so an untagged repo stamps
     `dev`. Today `check` flags this form as a C6.2 finding on xy.
   - The pipeline caches the Nix store and the Go module cache.
   - `workflow: rules` start no pipeline for `bin-v*` tags. This is
     GitLab only, because GitHub's tag trigger already skips them. Stage
     3 keeps it. xmr does not have it: its `workflow: rules` start a
     pipeline for every tag (`if: '$CI_COMMIT_TAG'`), and its `upload`
     and `release` jobs use the same bare `if: '$CI_COMMIT_TAG'`. So a
     `bin-v*` tag starts a pipeline with publish jobs there. Under the
     C6.5 publish-job rule xmr does not plainly conform. The Stage 5
     fixture "built from xmr's shape" must use xy's tag rule,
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
8. **xmr has a release-notes bug (found after the plan was written).**
   xmr's `cliff.toml` had the legacy unanchored `tag_pattern = "v[0-9]*"`.
   It is a regex, so it also matches the `bin-vX.Y.Z` tags that
   `promote-stable` creates. Every xmr release body from v0.1.1 to v0.1.7
   spanned every earlier release: the tag message of v0.1.N has N+1
   release sections.
   - The fix is xmr commit `9875f59` (branch
     `fix/cliff-tag-pattern-anchor`), merged by MR !19 as `805c911`. It
     was first released in v0.1.8, whose tag message has one section.
   - The owner decided not to repair the published release bodies.
   - xy has had the anchored pattern since `3588b23`.
   - T39 noted the mechanism when it added the `bin-` tags. Parity
     divergence D9 kept the legacy pattern as accepted, and the playbook
     flagged it as an advisory item only. That was not enough to catch
     xmr.
   - **Decision.** The owner approved a new `check` audit (Stage 5,
     step-38). C6.2 reports the legacy unanchored `tag_pattern` when the
     repo has `bin-v*` tags, on both forges. This reverses D9 in part. When
     the repo has no `bin-v*` tags, the D9 tolerance stays, because there
     is nothing for the pattern to match by mistake. The v1.8 history row
     says plainly that a tool with the bug is the one case that does not
     conform without a change.

## Not in scope

- Toolsmith's own repo stays on GitHub.
- No dual-forge publishing or mirror fan-out (xy R8).
- No change to `promote-stable`. It already detects GitHub or GitLab
  (T39).
- No backport into xy or xmr. This Matter writes backport notes only.

## Where the rest of the plan lives

Stages 2–8 (skeleton split, GitLab overlay, `new --forge`, `check` for
GitLab, reverse backports from xy, docs and playbook, dogfood on the
self-hosted instance) live in the wip Matter, not here. Each Stage adds
a section to this file when it forces a choice the contract does not say.

## Stage 5 — how `check` audits GitLab

Stage 5 implements D4 and the step-38 audit in
`internal/verbs/check/audit.go`.

- **Forge detection.** The GitHub audit runs unless `.gitlab-ci.yml`
  exists and `.github/workflows/` does not. The GitLab audit runs when
  `.gitlab-ci.yml` exists. So a GitLab-only tree gets none of the "no
  `.github/workflows/ci.yml`" findings, both files give both audits (GitHub
  findings first), and a tree with neither keeps today's findings.
- **C1.1.** `CGO_ENABLED=0` (or `CGO_ENABLED: "0"`) anywhere in
  `.gitlab-ci.yml`, the same pattern as the GitHub CI file.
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
  GitHub). A reported line is the decoded line, without its `- `. xy and
  xmr both pass.
- **C6.5 images.** Every `image:` key is read, as a scalar or as a mapping
  whose `name:` is the reference; either may be an alias. It must contain
  `@sha256:` and 64 hex digits. `services:` images are not read.
- **Invalid YAML.** The framing and image audits report one finding
  (`.gitlab-ci.yml is not valid YAML; framing and image pins not
  checked`) and nothing else. C1.1 falls back to the line pattern.
- **C1.1 on GitLab.** The line pattern, or a `variables:` mapping (top
  level or in a job) whose `CGO_ENABLED` is `0` or `{value: "0"}`.
- **Not audited.** The publish-job rule is read, not checked, so no
  `rules:` text is inspected. xmr's bare `if: '$CI_COMMIT_TAG'` therefore
  passes `check` (finding 3 stands). The corpus fixture `gitlab` uses xy's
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
