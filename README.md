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
clauses the conformance checker and tool code comments cite. The design
of record is in [engineering/](engineering/): the decisions, specs and
Matter records.

## Install

Prebuilt binaries exist for Linux amd64 and macOS arm64. Install the
binary, then project its skills:

```sh
curl -fsSL https://github.com/procrastivity/toolsmith/releases/latest/download/toolsmith-install.sh | sh
# or, in place of the installer, the stable track from Nix:
nix profile add 'github:procrastivity/toolsmith/stable'
toolsmith install    # project into every detected harness
toolsmith doctor     # report stale or drifted projections
```

The installer puts `toolsmith` in `~/.local/bin`. That directory must be on
`PATH`. With Nix, `nix profile upgrade toolsmith` moves to the newest
release. Run `toolsmith install` again after each upgrade.

[docs/install.md](docs/install.md) covers the rest: the installer's
`TOOLSMITH_VERSION` and `TOOLSMITH_INSTALL_DIR`, pinned Nix releases
(`bin-vX.Y.Z`), the unstable track, and a build from source.

## Use it

- **Migrate something that exists**: follow
  [Migrate an existing tool](docs/guides/migrate-an-existing-tool.md).
- **Bootstrap something new**: follow
  [Start a new tool](docs/guides/start-a-new-tool.md).

The binary carries CONTRACT.md, the playbook and the handoff kit:
`toolsmith doc` lists them, and `toolsmith doc <name>` prints one. The
[toolsmith commands](docs/reference/commands.md) page summarizes each
command.

## Documentation

- [docs/](docs/): the user documentation.
- [engineering/](engineering/): the engineering documentation, in layers.
  Start with the [overview](engineering/architecture/overview.md) and the
  [decisions](engineering/decisions/).
- [TOOLS.md](TOOLS.md): the fleet register.
- [evidence/](evidence/): conformance runs and smoke-test records.

## Develop

```
nix develop            # or direnv allow
make hooks             # pre-commit, both stages
make check             # lint, test, and the skeleton smoke test
```

The [tech stack](engineering/implementation/tech-stack.md) page lists
every target.

## Evolving the conventions

Change CONTRACT.md only through an ADR in
[engineering/decisions/](engineering/decisions/), and version it per
[ADR-0009](engineering/decisions/0009-contract-versioning.md). When a tool
teaches the contract something (the way ste9 taught it splice targets and
duo taught it the six drift states), the lesson lands here as a decision
plus a clause, not as tribal memory in one repo's comments. The former
T-numbers map to their pages in
[engineering/reference/former-ids.md](engineering/reference/former-ids.md).
