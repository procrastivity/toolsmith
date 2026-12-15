# toolsmith

The contract, playbook, and skeleton for procrastivity-style CLI tools:
agent-friendly Go binaries that install themselves into agent harnesses
(Claude Code, Codex, Pi, and kin) as generated, stamped, drift-checked
skills.

The shape was built once, deliberately, for `wip`; proven again by
`duo`; and re-derived at real cost by `ste9`. This repo exists so the
next tool (`clast` is first) copies instead of re-derives — and so the
conventions themselves have one home where their evolution is tracked
by decision.

## The idea in four commitments

1. Ship each tool as a **single static Go binary**.
2. Ship **tunable assets next to the binary**, not embedded in it
   (override → shipped default → embedded fallback).
3. The binary emits a **manifest** — its machine-readable
   self-description — and every harness integration is **generated
   from it**, stamped, and drift-checked. Nothing harness-side is
   hand-authored except per-harness judgment prose.
4. Install is two-step: put the binary on PATH, then
   `<tool> install <harness>` projects it into each harness.

The full normative text is [CONTRACT.md](CONTRACT.md), with numbered
clauses the conformance checker and tool code comments cite.

## Optional project-local runtime assets

The default asset chain remains XDG override → shipped share → embedded.
An override of `_skeleton/` does not cover the forge overlay: copies of
`.github/`, `scripts/install.sh`, `contrib/release`, `contrib/publish-unstable`
and the two scripts tests must live in `_forge/github/` of the override
directory, or the shipped overlay wins.
For an opted-in runtime read, `--project-root PATH` selects one exact
project root; it is never inferred from Git, the current directory, or an
environment variable. For example, toolsmith can serve a local version of
the already-shipped migration guide from
`/work/acme/.toolsmith/assets/playbook/migrate.md`:

```sh
toolsmith --project-root /work/acme doc playbook/migrate.md
(cd /work/acme/subdir && toolsmith --project-root .. doc playbook/migrate.md)
```

Only known shipped names can be replaced; a missing local file falls back
through the normal chain, while an invalid or unsafe selected path refuses.
`toolsmith doc` listing, `CONTRACT.md`, manifest, install, and doctor do not
read the selected root. Other commands are affected only when their runtime
reader explicitly opts in; see C5.5.

## Install

Install the binary with the release installer:

```sh
curl -fsSL https://github.com/procrastivity/toolsmith/releases/latest/download/toolsmith-install.sh | sh
```

It installs `toolsmith` to `~/.local/bin` by default; ensure that directory
is on `PATH`. Set `TOOLSMITH_VERSION` in the environment to pin a release
tag instead of using the latest release. Currently supported binaries are
Linux amd64 and macOS arm64.

This command installs only the binary. Once it is on `PATH`, project its
skills into detected harnesses, or target one harness, separately:

```sh
toolsmith install
toolsmith install <harness>
```

`curl | sh` executes the fetched installer before any checksum check. The
installer verifies the selected binary against `SHA256SUMS` fetched from
the same release before writing the destination; this does not authenticate
the installer script or guarantee a benign origin.

With Nix, install the same release binary from the `stable` branch:

```sh
nix profile install github:procrastivity/toolsmith/stable
```

`stable` names the latest release. To pin one release, use its
`bin-vX.Y.Z` tag, for example
`nix profile install github:procrastivity/toolsmith/bin-v0.0.3`. Both
hold a generated flake that installs the release's prebuilt binary, so
Nix compiles nothing. `contrib/promote-stable` writes them after each
release. The `vX.Y.Z` tags and `main` build from source.

To follow `main` between releases, install the newest unstable build
(a prebuilt binary, not a release):

```sh
nix profile install 'github:procrastivity/toolsmith?ref=unstable'
```

Only the newest 10 unstable builds stay downloadable, so pin `stable` or a
`bin-vX.Y.Z` tag when a pin must last.

Unstable builds run daily, after each successful release, and by hand with
`contrib/release --unstable`. They build current `main` only when it changed
since the last unstable build; they never copy the stable branch.

## Two entry modes

- **Migrating something that exists** — a Claude skill, a plugin, a
  marketplace entry, an output style, scripts around a prompt. Start at
  [assets/playbook/intake.md](assets/playbook/intake.md): it classifies what you
  have, maps each part to a contract slot, and tells you what to ask
  the owner when it is not sure. Then
  [assets/playbook/migrate.md](assets/playbook/migrate.md) runs the staged
  conversion.
- **Bootstrapping something new** — no legacy, no parity oracle. Go
  straight to [assets/playbook/bootstrap.md](assets/playbook/bootstrap.md) and
  `toolsmith new`.

## What is in here

| Path | What |
|---|---|
| [CONTRACT.md](CONTRACT.md) | The versioned cross-tool contract (normative). |
| [DECISIONS.md](DECISIONS.md) | Register of decisions that shaped the contract (T-numbers). |
| [TOOLS.md](TOOLS.md) | Fleet register: every tool, its contract version, its status. |
| [assets/playbook/](assets/playbook/) | Intake, migrate, bootstrap, port-spec, parity-gate, new-harness-target, release-and-hygiene. |
| [assets/handoff-kit/](assets/handoff-kit/) | Templates for running a conversion as its own planning sidecar (HANDOFF, seed cards, workplans) — the wip-reboot process, productized. |
| [assets/_skeleton/](assets/_skeleton/) | A compiling Go module with `toolname` placeholders: the shared files (chassis, manifest, one worked harness target, hygiene). |
| [assets/_forge/](assets/_forge/) | Whole-file forge overlays laid over the skeleton by `new` (`github/`: CI workflows, installer, release and unstable drivers, their tests; `gitlab/`: the same for GitLab, with `.gitlab-ci.yml` in place of the workflows). |
| [cmd/toolsmith](cmd/toolsmith) | The binary: its `new` verb instantiates the skeleton, its `check` verb audits a repo against the contract's mechanical clauses. |
| [evidence/](evidence/) | Conformance runs and skeleton smoke-test records. |

Per-tool notes live in each tool's own repo, not here. A tool's
`.toolsmith/backport.md` holds the fixes that flow from toolsmith into the
tool, and its `.toolsmith/feedback.md` holds the gaps the tool found in
toolsmith's contract, skeleton, playbook or checker. This repo holds
neither file for any other tool. `.toolsmith/assets/` is also toolsmith's
project-local asset directory (T38), so the notes share the `.toolsmith/`
directory. Each item heading (`**N. Title (Cx.y).**`) may carry a status
line on the first non-blank line after it: `Status: open`, `Status: landed <commit>` or
`Status: declined — <reason>`, optionally followed by `; backlog <entry-id>`;
an item without one is `unmarked` (T49).

`contrib/fleet-audit` is the read-only audit of the whole family: one row per
tool, read from each default branch, with the release, installer, vendoring,
stable and unstable features, the C3.10 result and the notes counts by
status. It finds tools from the TOOLS.md register, from the sibling checkouts
that hold per-tool notes, and from `fleet.tools` in
`${XDG_CONFIG_HOME:-~/.config}/toolsmith/config.yaml` (T49). It needs bash 4+
and GNU coreutils, so run it in the dev shell. Run `contrib/fleet-audit --help`.

## Using it

```
nix develop            # or direnv allow
make check             # shellcheck + instantiate the skeleton and build/test it
make hooks             # pre-commit, both stages
make build             # bin/toolsmith

bin/toolsmith new clast --dir ~/Code/clast-go
cd ~/Code/clast && toolsmith new             # mostly-bare existing project, in place
cd ~/Code/LDS && toolsmith new --name lds     # keep an uppercase or neutral checkout name
bin/toolsmith new docker-extras --dir ~/Code/docker-extras
bin/toolsmith new tool --forge gitlab --module gitlab.example.com/team/tool   # a GitLab tool
bin/toolsmith check ~/Code/wip
bin/toolsmith doc                       # list the contract, playbook and kit
bin/toolsmith doc playbook/intake.md    # print one
bin/toolsmith skeleton _skeleton/Makefile | diff - Makefile
```

Use an exact `_skeleton/` path from `toolsmith manifest --json`. `skeleton`
prints the bytes covered by that entry's `sha256`, from the installed asset
tree or the binary's embedded fallback. It ignores project and XDG overrides
and leaves `toolname` placeholders intact. Add `--json` for `path`, `source`
and `content`.

With no positional name, `new` uses the current directory's basename as
the tool name, unless `--name` overrides it in place. `--name` cannot be
combined with a positional name or `--dir`; a positional name selects a fresh target.
Names use lowercase ASCII letters and digits in hyphen-separated segments,
starting with a letter (no leading, trailing or repeated hyphens). For
`docker-extras`, the executable, module default, config/share paths and
harness artifacts retain the hyphen; Go package and Nix binding identifiers
use `dockerextras`, and environment variables use `DOCKER_EXTRAS`.
In-place mode leaves existing `README.md`, `.gitignore`, and `LICENSE`
untouched and refuses other skeleton path collisions before writing. It
does not initialize Git, stage, or commit in this mode; review the generated files and reconcile
the retained files yourself. For an existing implementation rather than
a mostly-bare project, use `toolsmith doc playbook/migrate.md`.

`--forge github|gitlab` picks the forge (default `github`). With
`--forge gitlab`, `--module <host>/<group>[/<subgroup>]/<project>` is
required: the repository web URL is `https://<module>`. `new` refuses a
`github.com` module and a module with a port. A GitLab tool gets
`.gitlab-ci.yml` instead of `.github/workflows/`, GitLab URLs in the
installer and README, and a checklist block for the one-time project setup
(`toolsmith doc playbook/release-and-hygiene.md`). `--no-git` skips the
verb's own `git init` and first commit.

The binary carries CONTRACT.md, the playbook and the handoff-kit. A
conversion therefore needs no clone of this repo: `toolsmith doc` lists
them, and `toolsmith doc <name>` prints one (T28).

A conversion normally runs as an agent-seeded session: create a sidecar
planning repo from `toolsmith doc handoff-kit/sidecar-README.md`, seed
the session with CONTRACT.md + the playbook page for your entry mode +
the handoff, and let the workplans drive. The skeleton and binary do the
mechanical part either way.

## Evolving the conventions

Change CONTRACT.md only through a DECISIONS.md entry (T-number), and
version per T20. When a tool teaches the contract something (the way
ste9 taught it splice targets and duo taught it the six drift states),
the lesson lands here as a decision plus a clause — not as tribal
memory in one repo's comments.
