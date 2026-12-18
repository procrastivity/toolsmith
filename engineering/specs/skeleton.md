# The skeleton

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

The skeleton, `assets/_skeleton/`, is the compiling Go module that `toolsmith new` instantiates. This page records its hygiene, flake and README conventions. The drift gate (`drift/drift_test.go`) keeps toolsmith and the skeleton byte-identical after substitution.

**Related Documents**:

- [ADR-0003](../decisions/0003-compiling-skeleton.md): the compiling skeleton.
- [ADR-0020](../decisions/0020-pinned-vendor-hash.md): the pinned `vendorHash`.
- [The release kit](release-kit.md).

---

## Behavior

### `make hooks` installs both pre-commit stages

Former ID: T15.

`make hooks` installs both pre-commit stages (C6.6). wip shipped the one-stage gap; ste9 fixed it; the skeleton ships the fix.

### The golden-safe hygiene exclude

Former ID: T34.

The skeleton ships the golden-safe hygiene exclude: `trailing-whitespace` and `end-of-file-fixer` carry `exclude: '/testdata/'`, with the reasoning inline (*golden-excludes step-01*). `testdata/` is fixture bytes by Go convention, so a whitespace "fix" there is a silent golden break — prevention, not repair: both fixers pass on every file today. The posture is fleet-wide by convergent evolution, clast and ste9 having each reached it alone, and fleet adoption is also the cheapest form: the root chassis drift gate compares the two configs byte-for-byte after substitution, so an identical stanza on both sides needs no exemption at all, where a per-tool call would force a permanent `textExemption` to keep fresh forever. The exclude is inert in a tree with no fixtures (the skeleton has none today) and correct the moment a generated tool grows them. Chassis configuration, not a conformance obligation: no contract clause, and nothing for `check` to audit. Scope: `^vendor/`, clast's other half of the same stanza, is its own decision and is deliberately not taken here.

### `overlays.default`

Former ID: T35.

The flake exposes `overlays.default`, ported from clast into both `assets/_skeleton/flake.nix` and toolsmith's own `flake.nix`, and lands register-only — no new C1 clause and no checker extension (*overlays-default step-01*). `flake-utils.lib.eachDefaultSystem` yields per-system outputs only, so a downstream flake that wants the binary today has to reach into `inputs.toolsmith.packages.${system}.default` by hand; appending `// { overlays.default = final: prev: { toolsmith = self.packages.${prev.stdenv.hostPlatform.system}.default; }; }` after the call gives it `pkgs.toolsmith` instead — the conventional consumption surface for a single-package flake and the shape clast already publishes. Cheap parity, not a new idea. Fleet adoption rather than toolsmith-only, and for the drift reason T34 ratified for the `/testdata/` hygiene exclude: the root chassis gate compares `flake.nix` against the skeleton's byte-for-byte after a whole-content `toolsmith`→`toolname` substitution, comments included, so an identical block on both sides — the comment's `pkgs.toolsmith`/`pkgs.toolname` included — needs no exemption at all, where adopting it in toolsmith alone would add a third permanent `textExemption` beside vendorHash and `meta.description`, to be kept fresh forever on pain of the gate's own stale-exemption error. Same fleet path as T15 and T16. The skeleton's copy is inert until `toolsmith new` names a tool and correct the moment it does, so it adds no placeholder and no checklist step. Register-only because C1.6 fixes what the flake must contain (buildGoModule, the nixos channel, flake-utils, the `share/` postInstall) and deliberately says nothing about how a downstream flake consumes it; the only fact a checker could see is that the string `overlays.default` appears, which witnesses nothing about whether the overlay resolves (T24: conformance is derived from what was actually audited, never implied by a substring being present). Rejected: a C1.x clause with a **[check]** — it binds four shipped tools to carry an output none of them has today, for a convenience whose absence costs one attribute path. Rejected: clast's comment verbatim — its "(the bash line exposed the same shape)" clause records clast's own bash-to-Go cutover and is false of every other tool. Scope: the overlay names the package after the tool (`pkgs.toolsmith`, `pkgs.toolname`), clast's convention carried over; further flake outputs (`nixosModules`, a second named overlay) are each tool's own decision and are deliberately not taken here. Amended: the overlay reads `prev.stdenv.hostPlatform.system`, not `prev.system`. nixpkgs 26.05 renamed `system`, and each evaluation of the old name shows a warning. The new attribute also exists on the pinned nixos-25.05 channel, so the change is safe on both (xwf feedback item 1). Amended again: [ADR-0022](../decisions/0022-home-manager-module.md) takes one further output, `homeModules.default`, for every tool. See the next section.

### The Home Manager module

Decision: [ADR-0022](../decisions/0022-home-manager-module.md).

The skeleton's `flake.nix` and `contrib/binary-flake.nix.in` export `homeModules.default`, a Home Manager module. Toolsmith's own copies export it too, so the root chassis drift gate keeps all four equal after substitution. The module does both steps of C4.1 for a Home Manager user. It adds the package to `home.packages`. Then it runs `<tool> install` in the activation step `"<tool>-install"`, after `writeBoundary`.

The options are under `programs.<tool>`:

- `enable`.
- `package`: the default is the flake's package for `pkgs.stdenv.hostPlatform.system`. When the flake has no package for that system, evaluation stops with an error that names the option.
- `harnesses`: a list of `strMatching "[a-z0-9][a-z0-9-]*"`, so the activation script needs no shell quotes. The step runs `<tool> install <harness>` for each item. An empty list, the default, runs one plain `<tool> install`.
- `failOnInstallError`: when `false`, the default, a failed install shows a `warnEcho` that names `<tool> doctor`, and the activation continues. When `true`, the activation stops.

Each flake file holds the module text between `# BEGIN home-module` and `# END home-module`. A generated branch carries only `flake.nix`, `flake.lock` and a README, so the binary flake cannot import the module from a file. `scripts/home_module_test.go` fails when the two blocks differ, and when the block holds a token that `bf_render` reads as a placeholder (`@[A-Z_0-9]*@`). The skeleton text names the tool `toolname` and quotes it (`programs."toolname"`), as the overlay does.

To change the module, edit the block in `flake.nix`, copy it into `contrib/binary-flake.nix.in`, and do the same in the skeleton. Then run `make check`.

### The README and `docs/install.md`

Former ID: T50.

The skeleton README is a short first-reader page, and the install detail lives in a skeleton-shipped `docs/install.md`, register-only — no new C-clause (*skeleton-readme-shape*). The README carries TODO slots for what the tool does, its skills (a table when it ships more than one) and its safety rule when it writes to an outside service; prerequisites; one install block with the curl installer, `<tool> install` and `<tool> doctor`; the rule to run `<tool> install` after each upgrade; and the toolsmith-contract paragraph under Develop. `docs/install.md` holds the installer's `<TOOL>_VERSION` and `<TOOL>_INSTALL_DIR`, the Nix `stable` and `bin-vX.Y.Z` refs, the unstable track and the source build; the GitLab overlay replaces both files, and the overlay parity test allows them to differ only on an install command line. The README drops the C5.5 section, which described chassis internals that a tool has only after it opts in; the bootstrap playbook says such a tool documents the capability in its own docs. Install commands use `nix profile add`, the current name of `nix profile install`; GitLab refs keep the path without `.git`, because a `.git` ref names the profile entry after the whole URL and `nix profile upgrade <tool>` then matches nothing (release-and-hygiene.md, "Nix install refs"). C7.5 still holds: the README states what the tool is, the install two-step and the design of record. Toolsmith carries the substituted guide as its own `docs/install.md`, because the drift gate has no exemption for a skeleton-only file. Fresh tools get the new shape; existing tools adopt it in their own time, as with T37. Rejected: a README link to a guide each tool writes itself, because it loses the forge-correct refs that `new` renders; keeping the C5.5 section, because it is untrue in every tool that never opts in.

### The Nix `stable` line in the README

Former ID: T51.

The skeleton README's install block gives the Nix `stable` line as an alternative to the installer, and every GitHub Nix ref uses the path form `github:<owner>/<tool>/<ref>`, register-only — no new C-clause (*readme-stable-nix*, amends T50). The line comes after the curl installer, under a comment that is the same on both forges, and before `<tool> install` and `<tool> doctor`: `github:<owner>/<tool>/stable` on GitHub, `git+https://<module>?ref=stable` on GitLab. Only the stable track goes in the README; pins, the unstable track and the source build stay in `docs/install.md`. On GitHub, the path form is the one form for `stable`, `unstable`, `bin-vX.Y.Z` and `vX.Y.Z` (checked with Nix 2.35: all four resolve, and the `stable` and `unstable` entries are named `<tool>`, so `nix profile upgrade <tool>` finds them); the query form `github:<owner>/<tool>?ref=<ref>` that the unstable refs used is gone from the skeleton, the playbook and `publish-unstable`, and the overlay parity test refuses it in the shared README and install guide. GitLab keeps `git+https://<module>?ref=<ref>`, without `.git` (T50). Fresh tools get the new line; existing tools adopt it in their own time, as with T37. Rejected: the unstable line in the README, because a first reader wants a release.

### Brand files in `art/`

Former ID: T53.

A tool keeps its logo and other brand files in a top-level `art/` folder, never in `assets/`, and the skeleton README opens with an optional logo slot, register-only — no new C-clause and no checker extension (*skeleton-logo-slot*). `assets/` is the `go:embed` tree and the shipped share tree (C5.1), so a file there goes into every release binary. The slot is a `TODO(<tool>)` paragraph, then `<img src="art/<tool>-icon.svg" alt="<tool> logo" width="96">` on its own line, a blank line and `# <tool>`; the author keeps the line when the tool has a logo and deletes it when it has none. An HTML `img`, because Markdown cannot set a size; its own line, so the H1 stays plain text for a tool that reads the first heading; no `align`, because GitLab may drop it and the plain line looks the same on both forges; a direct link into `art/`, so there is no copy. The icon is `<tool>-icon.svg` and its PNG sizes are `<tool>-icon-<px>.png`. The shape was tried in a GitLab tool on 2026-12-15 and approved by the owner. The bootstrap playbook ("Brand files in `art/`") and toolsmith's agent guidance name the folder; the playbook adds the commit rules: no executable bit on image files, and C2PA metadata removed from an SVG when it is not wanted. No clause and no check, because the folder is optional. Fresh tools get the slot; existing tools adopt it in their own time, as with T37. Rejected: brand files in `assets/` (every binary carries them); a Markdown image (no size); `align="center"` (GitLab may drop it); the logo inside the H1 (a tool that reads the first heading gets HTML); `<tool>.svg` (the approved shape names `<tool>-icon.svg`, and the suffix says which brand file it is).
