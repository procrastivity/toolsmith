# Install toolsmith

The [README](../README.md) has the quick install. This guide has the other
ways to install toolsmith: a pinned release, Nix, the unstable track, Home
Manager and a build from source.

Prebuilt binaries exist for Linux amd64 and macOS arm64. On another
platform, build from source.

Installing the binary is separate from projecting its skills into a
harness. After each install or upgrade, run:

```sh
toolsmith install    # project into every detected harness
toolsmith doctor     # report stale or drifted projections
```

`toolsmith install <harness>` targets one harness, and
`toolsmith uninstall <harness>` removes exactly what install wrote.

## The installer

```sh
curl -fsSL https://github.com/procrastivity/toolsmith/releases/latest/download/toolsmith-install.sh | sh
```

The installer downloads the binary for this platform, checks it against
the release's `SHA256SUMS` and puts it in `~/.local/bin`. That directory
must be on `PATH`. Two environment variables change what it does:

- `TOOLSMITH_VERSION=v1.2.3` installs that release instead of the latest.
- `TOOLSMITH_INSTALL_DIR=<dir>` installs into `<dir>` instead of
  `~/.local/bin`.

Set them for `sh`, not for `curl`:

```sh
curl -fsSL https://github.com/procrastivity/toolsmith/releases/latest/download/toolsmith-install.sh | TOOLSMITH_VERSION=v1.2.3 sh
```

`curl | sh` runs the fetched installer before any checksum check. The
checksum check covers the binary, not the installer script itself.

To upgrade, run the installer again.

## Nix

The `stable` branch holds a generated flake that installs the latest
release's prebuilt binary, so Nix compiles nothing:

```sh
nix profile add 'github:procrastivity/toolsmith/stable'
nix profile upgrade toolsmith    # later, to move to the newest release
```

To pin one release, use its `bin-vX.Y.Z` tag, which holds the same kind of
flake:

```sh
nix profile add 'github:procrastivity/toolsmith/bin-v1.2.3'
```

`contrib/promote-stable` writes both after each release.

## Unstable builds

To follow the default branch between releases, install the newest unstable build (a
prebuilt binary, not a release):

```sh
nix profile add 'github:procrastivity/toolsmith/unstable'
```

Only the newest 10 unstable builds stay downloadable, so pin `stable` or a
`bin-vX.Y.Z` tag when a pin must last.

Unstable builds run daily, after each successful release, and by hand with
`contrib/release --unstable`. They build the current default branch only when it changed
since the last unstable build. They never copy the stable branch.

## Home Manager

The flake exports a Home Manager module. The module installs the binary
and runs `toolsmith install` on each activation, so the skills always match
the binary. A Home Manager rollback also puts back the skills of the old
generation.

Add the flake as an input:

```nix
inputs.toolsmith.url = "github:procrastivity/toolsmith/stable";
```

Then import the module and enable it:

```nix
imports = [ inputs.toolsmith.homeModules.default ];
programs.toolsmith.enable = true;
```

Each flake above works as the input: `stable`, a `bin-vX.Y.Z` tag,
`unstable`, a `vX.Y.Z` tag or the default branch.

The module has three more options:

- `programs.toolsmith.package`: the package to install. The default is the
  package of the input flake.
- `programs.toolsmith.harnesses`: the harnesses to install into, for
  example `[ "claude-code" ]`. The default, an empty list, installs into
  each harness that toolsmith finds on the host.
- `programs.toolsmith.failOnInstallError`: when `true`, a failed install
  stops the activation. The default, `false`, shows a warning and
  continues. For example, the install fails when someone changed a
  projected skill. To see which skill, run `toolsmith doctor`.

## Build from source

The `vX.Y.Z` tags and `main` build from source:

```sh
nix profile add 'github:procrastivity/toolsmith/v1.2.3'
```

Without Nix, build in a checkout with Go installed. `make build` writes
`bin/toolsmith`, stamped from the nearest `vX.Y.Z` tag:

```sh
make build
```
