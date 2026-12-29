# Fleet register

One row per public tool in the family. Every value comes from a command
or from the forge, not from memory. Update this table when a tool converts,
seals, drifts, or releases.

- **Tool**, **Repo**, **Forge**, **Language**: the tool's name, its usual
  checkout with the default branch (`` `~/Code/<tool>` (branch `main`) ``),
  the forge and repository
  (`GitHub [owner/repo](https://github.com/owner/repo)`), and its
  implementation language.
- **Contract**: the string that the tool's manifest declares (C3.6). Copy it
  from `<tool> manifest --json`. The string names the major version only
  (T24). It is not a conformance claim. Conformance comes from a checker run.
- **Reconciled minor**: the `contractReconciledMinor` field of the manifest
  (C3.10, T25), the contract minor that the tool was last reconciled
  against. `toolsmith check` reads the same field.
- **Release**: the latest release tag and its date on the forge, as
  `vX.Y.Z (YYYY-MM-DD)`, from `gh release list`. Unstable-track builds are
  not releases and are not listed.
- **Status**: what the tool is, its adoption story, known deviations, and
  the standing `toolsmith check` findings that no column already shows.

`none` is the only "no value" token. In Contract and Reconciled minor it
marks a manifest that does not carry the field, or a tool that has no
manifest. In Release it marks a repository with no release. Values are
plain text, not backticked.

To review the whole family, follow
[the fleet review](assets/playbook/fleet-review.md).

Conformance runs live in [evidence/](evidence/).
[The Stage 7 adjudicated run](evidence/2026-09-10-stage-7-adjudicated-run.md)
audited wip, duo, ste9, and toolsmith on 2026-09-10.

| Tool | Repo | Forge | Language | Contract | Reconciled minor | Release | Status |
|---|---|---|---|---|---|---|---|
| wip | `~/Code/wip` (branch `main`) | GitHub [procrastivity/wip](https://github.com/procrastivity/wip) | Go | toolsmith/v1 | none | v0.5.5 (2026-12-13) | Reference implementation. The contract was extracted from it; convergence items live in wip's [`.toolsmith/backport.md`](https://github.com/procrastivity/wip/blob/main/.toolsmith/backport.md). `toolsmith check`: C3.10 only (see Reconciled minor). |
| clast | `~/Code/clast` (branch `main`) | GitHub [procrastivity/clast](https://github.com/procrastivity/clast) | Go | toolsmith/v1 | none | v0.2.0 (2026-12-03) | First *foreign* conversion, tracked as the `clast-conversion` Matter. Converted from bash, evidence-only (no parity gate, no oracle — clast HANDOFF H4), planned in the `clast-reboot` sidecar. Cutover 2026-09-14: the Go line is `main`, the bash line is frozen at `bash-final`. Exercises the SessionStart-hook splice (C4.8) and a three-skill claude-code projection. The T33 release driver and T37 installer backport landed in [clast PR #54](https://github.com/procrastivity/clast/pull/54). Shape layout: flat (C8.4). Each of its three flows (`brief`, `retro`, `wake`) has a `plumbing <x>` document verb. `toolsmith check`: C3.10 only (see Reconciled minor). |
| lds | `~/Code/lds` (branch `main`) | GitHub [procrastivity/lds](https://github.com/procrastivity/lds) | Go | toolsmith/v1 | 10 | v0.0.4 (2026-12-14) | Layered documentation for a project: an `engineering/` track in up to seven layers and a `docs/` user track. The CLI does the mechanics and one projected skill does the judgment. Made with `toolsmith new` v0.0.7 on 2026-12-09, then reconciled. `toolsmith check`: no findings. Known deviation: C5.5, because lds walks up from cwd to the nearest `.lds/` (owner decision). Gaps for toolsmith live in lds's [`.toolsmith/feedback.md`](https://github.com/procrastivity/lds/blob/main/.toolsmith/feedback.md). |
| ky | `~/Code/ky` (branch `main`) | GitHub [kybernata/ky](https://github.com/kybernata/ky) | Go | none | none | v0.0.0 (2026-12-03) | A small standalone foreground coding harness. Not a toolsmith conversion: it reuses toolsmith-derived hygiene tooling (the Toolsmith notice is retained in its docs). `toolsmith check`: C1.1 (`ci.yml` does not set `CGO_ENABLED=0`), C1.6 (`flake.nix` `postInstall` does not install assets), and C3.1 (see Contract). It also builds a second binary, `kyl`. |
| ky-tavily | `~/Code/ky-tavily` (branch `main`) | GitHub [kybernata/ky-tavily](https://github.com/kybernata/ky-tavily) | Go | toolsmith/v1 | 7 | v0.0.0 (2026-12-09) | A Tavily search client with a CLI and a stdio MCP endpoint, plus generated skills. Generated with `toolsmith new`. `toolsmith check`: C3.10 only (see Reconciled minor). |
| docker-extras | `~/Code/docker-extras` (branch `main`) | GitHub [procrastivity/docker-extras](https://github.com/procrastivity/docker-extras) | Go | none | none | v0.1.2 (2026-11-05) | Small `docker-*` developer utilities. Not a conformance claim: it reused toolsmith's Cobra CLI conventions as dogfood and omits the manifest and harness projection. `toolsmith check`: C1.1 (twice, `CGO_ENABLED`), C2.1 (no `.golangci.yml`), C3.1 (see Contract), C6.2 (`cliff.toml` tag pattern), and C6.5 (twice, CI and release do not run through `nix develop --command`). |
| toolsmith | `~/Code/toolsmith` (branch `main`) | GitHub [procrastivity/toolsmith](https://github.com/procrastivity/toolsmith) | Go | toolsmith/v1 | 2 | v0.0.9 (2026-12-10) | Self-conversion, tracked as the `toolsmith-binary` Matter: the contract's first dogfood (T19). The Stage 7 adjudicated run found `toolsmith check` clean on this repo at `7b69b4a`, over the clauses that the checker audits (T24). Cutover deleted `contrib/check-contract`, `contrib/new-tool.sh`, and `contrib/parity-check`; the gate passed at the point of deletion ([evidence/2026-09-10-parity-final.md](evidence/2026-09-10-parity-final.md)). The Matter is not sealed. `toolsmith check`: C3.10 only (see Reconciled minor). |
