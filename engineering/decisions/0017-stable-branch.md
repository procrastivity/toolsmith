# ADR-0017: Nix installs the release binary from a generated stable branch

**Status**: accepted

**Date**: 2026-11-11

**Decision-Makers**: TODO: name the decision makers.

## Context

The decision register recorded this choice as T39. The register kept each decision in one entry, with its reasons inline, so the reasons are part of the decision text below.

## Decision

Nix installs the release binary from a generated `stable` branch, register-only — no new C6 clause and no checker extension. `contrib/promote-stable vX.Y.Z` (skeleton and toolsmith, byte-identical after substitution) reads the release's `SHA256SUMS`, downloads **both** release binaries and hashes them against it (with `sha256sum`, not `nix store prefetch-file`, which skips the download when the store already holds the expected hash), renders `contrib/binary-flake.nix.in` through the shared `contrib/lib/binary-flake.sh` (inputs: nixpkgs only, pinned to the rev in the tag's `flake.lock`; packages for `x86_64-linux` and `aarch64-darwin` from `fetchurl`; the same `overlays.default` as T35), builds it on the host, and pushes it as a fast-forward child of the previous `stable` commit. `contrib/release` runs it with `--wait 1800` after a release from `main` only, so a maintenance-branch release cannot pull `stable` onto a side line. A flake input cannot ask for the newest `v*` tag, so Nix users need a ref that moves; it must install the same binary the curl installer gets (T37), with the tag stamp, not a rebuild. The binary flake has to be written after CI publishes, because it carries the binaries' hashes, so it cannot live in the tagged commit. The script refuses a tag not on the remote's default branch or not newer than the version `stable` names; the stable tree has no CI config, so pushing it starts no pipeline on any forge; protect `stable` against force push and deletion, and the `bin-v*` tags against update and deletion. Origin: an internal tool whose `stable` was the release commit and so built from source on every install — the trap this shape avoids. C6.1 holds: the tag push is still the release, and `stable` is a distribution convenience derived from it.

---

## Notes

Rejected: `stable` as the release commit (source build on the host); CI pushing `stable` (needs a token that can push a protected branch, in every tool); a binary cache such as Cachix (a consumer's `inputs.nixpkgs.follows` changes the derivation and misses the cache); a moving `latest` tag (git treats tags as fixed). Scope: the generated flake has no `share/` tree, because the binaries embed their assets; tools with other release assets adapt the template's `assets` set.

- The release kit that runs `promote-stable` is in [The release kit](../specs/release-kit.md).

## Amendments

### 2026-11-11 - Immutable bin- tags and forge detection

Every release gets the same binary flake as an immutable `bin-vX.Y.Z` tag, pushed atomically with `stable`; `--tag-only` writes the tag alone for an older or non-main release, reusing `stable`'s tip when it already installs that release. A pinned install must be a binary too, and the `vX.Y.Z` commit cannot carry the hashes: the binaries are built after the tag and embed its commit. The `bin-` prefix keeps the tags outside `describe --match 'v[0-9]*'`, but git-cliff does see them: its `tag_pattern` is a regex, and the old unanchored `v[0-9]*` matched inside `bin-v0.0.4`, so release notes silently spanned every earlier release; the anchored `^v[0-9]+\.[0-9]+\.[0-9]+$` is what keeps `bin-` tags out. Forge detection: `github.com` is GitHub, `gitlab.*`, `*.gitlab.*` and `gitlab-*` are GitLab, any other host is an error unless `TOOLNAME_FORGE` (`github`|`gitlab`) names the forge or `TOOLNAME_FORGE_HOST` names a recognizable host; `TOOLNAME_REPO_PATH` corrects only the repository path and does not by itself clear the error; `--dry-run --assets-dir DIR` renders and builds from local assets with no forge.

### 2026-12-14 - The default branch is read from the remote

The script refused a tag that was not on `origin/main`. Now it refuses a tag that is not on the default branch of the remote (T48). See [The release kit](../specs/release-kit.md).
