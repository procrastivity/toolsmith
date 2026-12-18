# ADR-0022: The skeleton flakes ship a Home Manager module

**Status**: accepted

**Date**: 2026-12-18

**Decision-Makers**: the toolsmith owner.

## Context

C4.1 makes distribution two-step: install the binary, then run
`<tool> install` so that the binary projects its skills into each
harness. A Home Manager user gets the first step from the flake, but
must do the second step by hand after each switch. A Home Manager
rollback puts back the old binary. The skills stay at the new version
until someone runs `<tool> install` again.

The skeleton flakes export `packages` and `overlays.default`. The
`overlays.default` decision (former T35, in
[The skeleton](../specs/skeleton.md)) left further flake outputs, such as
`nixosModules`, to each tool.

xwf, a private tool made with `toolsmith new`, exports a Home Manager
module that runs `xwf install` on each activation. A rollback runs the
activation of the old generation, so it also puts back the skills of that
generation. xwf tested a rollback to an older release and forward again,
and `doctor` showed `current` after each step. xwf proposed the module for
the skeleton in its `.toolsmith/feedback.md`, item 2. The same module fits
every tool, because every skeleton tool projects skills (ADR-0008).

The module gives every tool a public flake output and a public option
namespace. Users' configurations depend on both, so the choice is
expensive to reverse.

## Decision

1. The skeleton's `flake.nix` and `contrib/binary-flake.nix.in` export
   `homeModules.default`, a Home Manager module. Toolsmith's own copies
   of the two files export it too, so the root chassis drift gate keeps
   them equal to the skeleton.
2. The module has these options under `programs.<tool>`:
   - `enable`.
   - `package`. The default is the package of the flake for
     `pkgs.stdenv.hostPlatform.system`.
   - `harnesses`, a list of harness names, each of type
     `strMatching "[a-z0-9][a-z0-9-]*"`. The default is the empty list.
   - `failOnInstallError`, a boolean. The default is `false`.
3. When `enable` is true, the module adds the package to `home.packages`
   and adds one `home.activation` step after `writeBoundary`. The step
   runs `<tool> install <harness>` once for each harness in `harnesses`.
   When `harnesses` is empty, it runs `<tool> install` once, which
   installs into each harness that the tool finds on the host.
4. When an install fails and `failOnInstallError` is false, the step
   shows a warning that names `<tool> doctor`, and the activation
   continues. When `failOnInstallError` is true, the activation stops.
   The default is to continue, because `install` refuses to overwrite a
   skill that someone changed, and one changed skill must not stop a
   whole `home-manager switch`.
5. The module writes no skill files itself. `<tool> install` writes them,
   so they are written, never linked (C4.3), and the install receipt
   stays true (C4.4, C4.8).
6. Each flake file holds the module text between `# BEGIN home-module`
   and `# END home-module`. A test in the skeleton's `scripts/` fails when
   the two blocks differ. It also fails when the block holds a token that
   `bf_render` reads as a placeholder (`@[A-Z_0-9]*@`). The skeleton text
   names the tool `toolname`, as the overlay does, so `toolsmith new`
   names it.
7. The flakes export only `homeModules`. They do not export the older
   name `homeManagerModules`.
8. This is register-only: no new C-clause and no checker extension.
   CONTRACT.md stays at v1.11.

## Consequences

### Positive

- A Home Manager user gets both steps of C4.1 from one option.
- A Home Manager rollback also rolls back the skills.
- The binary stays the only writer of the skill files, so `doctor`,
  `install --force` and `uninstall` work as before.

### Negative

- The module text is in four files in toolsmith. The drift gate and the
  marker test keep them equal, but a change to the module touches all
  four.
- `programs.<tool>` and its options are public API for every tool. A
  change to them is a breaking change for that tool's users.
- Each fleet tool needs a backport item to adopt the module.

### Neutral

- When `contrib/promote-stable` promotes an older tag, the binary flake
  gets the current module text with the older binary. The module calls
  only `<tool> install`, which every release has (C4.1), so the pair
  works.
- The module adds no flake input. `lib.hm` comes from the Home Manager
  configuration that imports the module (C1.5).

---

## Notes

Rejected:

- Put the module in its own file, such as `nix/home-module.nix`, and
  import it from both flakes. A generated `stable`, `bin-vX.Y.Z` or
  `unstable` branch carries only `flake.nix`, `flake.lock` and a README
  (ADR-0017). `promote-stable` and `publish-unstable` would have to copy
  the file from the tag, for both forges. Also, a tag older than the
  module has no such file.
- Build the skills in the Nix store and link them into the harness
  directories. C4.3 says projected artifacts are written, never
  symlinked, and the install refuses a link at a destination or a parent.
  Store files are also read-only, so `install --force` and `uninstall`
  would fail on them.
- Write home-relative roots in the install receipt, so that a receipt
  stays valid across Home Manager generations. With links, Home Manager
  would own the files while the receipt says that the tool owns them
  (C4.4, C4.8, T40). The module gives the rollback without this change.
- Also export the alias `homeManagerModules`. It serves configurations
  that use the older name, and a new skeleton output has none. With the
  alias, `nix flake check` warns `unknown flake output` in every tool. A
  tool that already exported the older name can keep its own alias.
- Also export `nixosModules`. Projection writes into a user's home
  directory, so it belongs to the user's Home Manager configuration, not
  to the system configuration.
- Add a C4 clause with a **[check]**. It would bind every shipped tool to
  carry the output. A checker could see only that the string
  `homeModules` is present, which proves nothing about the module (T24).

- Amends the `overlays.default` section of
  [The skeleton](../specs/skeleton.md) (former T35), which left further
  flake outputs to each tool.
- Related to [ADR-0008](0008-one-worked-harness-target.md) and
  [ADR-0017](0017-stable-branch.md).

## Amendments
