TODO(toolname): if the tool has a logo in art/, keep the logo line
below and delete this paragraph. If it has no logo, delete this
paragraph and the logo line. For where brand files go, run
`toolsmith doc playbook/bootstrap.md` ("Brand files in art/").

<img src="art/toolname-icon.svg" alt="toolname logo" width="96">

# toolname

TODO(toolname): one paragraph on what this tool is and who it is for.

TODO(toolname): what it does. Name each skill it projects and what the
skill is for: a table (skill, what it does) when it ships more than one.
When it writes to an outside service (a tracker, a forge, a chat), state
its safety rule here: what it never does without a person's approval.

## Prerequisites

- TODO(toolname): the CLIs it calls and how to log in to them, for
  example `gh auth login` or `glab auth login`. Delete this item when
  it calls none.
- Prebuilt binaries exist for Linux amd64 and macOS arm64. On another
  platform, build from source ([docs/install.md](docs/install.md)).

## Install

```sh
curl -fsSL https://github.com/procrastivity/toolname/-/releases/permalink/latest/downloads/toolname-install.sh | sh
# or, in place of the installer, the stable track from Nix:
nix profile add 'git+https://github.com/procrastivity/toolname?ref=stable'
toolname install    # project into every detected harness
toolname doctor     # report stale or drifted projections
```

The installer puts `toolname` in `~/.local/bin`. That directory must be on
`PATH`. With Nix, `nix profile upgrade toolname` moves to the newest
release. Run `toolname install` again after each upgrade, so the projected
skills match the new binary.

[docs/install.md](docs/install.md) covers the rest: the installer's
`TOOLNAME_VERSION` and `TOOLNAME_INSTALL_DIR`, pinned Nix releases
(`bin-vX.Y.Z`), the unstable track, and a build from source.

## Develop

Built on the [toolsmith contract](https://github.com/procrastivity/toolsmith)
(`toolsmith/v1` — the manifest declares it): a single static Go binary
that projects itself into agent harnesses as generated, stamped skills.

```
direnv allow      # or: nix develop
make check        # lint + test
make hooks        # pre-commit, both stages
```

Version stamps come from `vX.Y.Z` release tags (`git describe --match
'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*'`); an untagged checkout
stamps `dev`. Pushing an annotated `vX.Y.Z` tag is the only human release
action, and the first release is explicit: `contrib/release v0.0.0`.
CHANGELOG.md is generated per release, never committed.

## Design of record

TODO(toolname): name where the design of record lives (a sidecar planning
repo, docs/ — whatever this tool uses), so a reader knows where decisions
come from.
