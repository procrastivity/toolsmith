# Fleet register

One row per public tool in the family. Every value comes from a command
or from the forge, not from memory. Update this table when a tool converts,
seals, drifts, or releases.

- **Tool**, **Repo**, **Forge**, **Language**: the tool's name, its usual
  checkout (`~/Code/<tool>`) with the default branch, where its public
  repository lives, and its implementation language.
- **Contract**: the string that the tool's manifest declares (C3.6). Copy it
  from `<tool> manifest --json`. `pre-v1` marks a tool whose manifest
  declares no contract string, and `none` marks a tool that has no manifest
  verb. The string names the major version only (T24). It is not a
  conformance claim. Conformance comes from a checker run.
- **Reconciled minor**: the `contractReconciledMinor` field of the manifest
  (C3.10, T25), the contract minor that the tool was last reconciled
  against. `toolsmith check` reads the same field. `none` marks a manifest
  that does not carry the field.
- **Release**: the latest release tag and its date on the forge, as
  `gh release list` reports it. Unstable-track builds are not releases and
  are not listed. `none` marks a repository with no release.
- **Status**: what the tool is, its adoption story, known deviations, and
  the standing `toolsmith check` findings.

Conformance runs live in [evidence/](evidence/).
[The Stage 7 adjudicated run](evidence/2026-09-10-stage-7-adjudicated-run.md)
audited wip, duo, ste9, and toolsmith on 2026-09-10.

| Tool | Repo | Forge | Language | Contract | Reconciled minor | Release | Status |
|---|---|---|---|---|---|---|---|
| wip | `~/Code/wip` (branch `main`) | GitHub: [procrastivity/wip](https://github.com/procrastivity/wip) | Go | `toolsmith/v1` | none | v0.5.5 (2026-12-13) | Reference implementation. The contract was extracted from it; convergence items live in wip's [`.toolsmith/backport.md`](https://github.com/procrastivity/wip/blob/main/.toolsmith/backport.md). `toolsmith check` reports one finding: C3.10, the manifest carries no `contractReconciledMinor`. |
| ste9 | `~/Code/ste9` (branch `main`) | GitLab, with a public GitHub mirror: [simensen/ste9](https://github.com/simensen/ste9) | Go | `toolsmith/v1` | none | v0.0.2 (2026-09-22) | Adoption, tracked as the `toolsmith-adoption` Matter: the bespoke Go migration has landed. Ships `install`/`uninstall`/`status`/`doctor`/`lint`/`version`/`manifest`. CI runs in nix on GitLab, and the repo also carries the GitHub workflows. `toolsmith check` reports one finding: C3.10, the manifest carries no `contractReconciledMinor`; it no longer reports the C6.5 findings that were once known-standing. The GitLab equivalence that those findings waited for landed in toolsmith as T42 (GitLab as a second forge, CONTRACT v1.8); the ste9 drafts called T37 and T38 predate that numbering, and toolsmith's own T37 and T38 are other decisions. `evidence/` and the reconstructed `docs/toolsmith-v1/port-spec.md` (C7.2/T14) are committed. Contributed C2.4 Silent, C4.8 splice/emit/variants, C4.9 data dir, C7.2 port-spec home, and the release driver (T33). Retro folds into CONTRACT v1.x when it seals. |
| clast | `~/Code/clast` (branch `main`) | GitHub: [procrastivity/clast](https://github.com/procrastivity/clast) | Go | `toolsmith/v1` | none | v0.2.0 (2026-12-03) | First *foreign* conversion, tracked as the `clast-conversion` Matter. Converted from bash, evidence-only (no parity gate, no oracle — clast HANDOFF H4), planned in the `clast-reboot` sidecar. Cutover 2026-09-14: the Go line is `main`, the bash line is frozen at `bash-final`. Exercises the SessionStart-hook splice (C4.8) and a three-skill claude-code projection. The T33 release driver and T37 installer backport landed in [clast PR #54](https://github.com/procrastivity/clast/pull/54). `toolsmith check` reports one finding: C3.10, the manifest carries no `contractReconciledMinor`. |
| lds | `~/Code/lds` (branch `main`) | GitHub: [procrastivity/lds](https://github.com/procrastivity/lds) | Go | `toolsmith/v1` | 10 | v0.0.3 (2026-12-14) | Layered documentation for a project: an `engineering/` track in up to seven layers and a `docs/` user track. The CLI does the mechanics and one projected skill does the judgment. Made with `toolsmith new` v0.0.7 on 2026-12-09, then reconciled. `toolsmith check` reports no findings. Known deviation: C5.5, because lds walks up from cwd to the nearest `.lds/` (owner decision). Gaps for toolsmith live in lds's [`.toolsmith/feedback.md`](https://github.com/procrastivity/lds/blob/main/.toolsmith/feedback.md). |
| ky | `~/Code/ky` (branch `main`) | GitHub: [kybernata/ky](https://github.com/kybernata/ky) | Go | none | none | v0.0.0 (2026-12-03) | A small standalone foreground coding harness. Not a toolsmith conversion: it reuses toolsmith-derived hygiene tooling (the Toolsmith notice is retained in its docs) but has no `manifest` verb. `toolsmith check` reports three findings: C1.1 (`ci.yml` does not set `CGO_ENABLED=0`), C1.6 (`flake.nix` `postInstall` does not install assets), and C3.1 (no `manifest --json`). It also builds a second binary, `kyl`. |
| ky-tavily | `~/Code/ky-tavily` (branch `main`) | GitHub: [kybernata/ky-tavily](https://github.com/kybernata/ky-tavily) | Go | `toolsmith/v1` | 7 | v0.0.0 (2026-12-09) | A Tavily search client with a CLI and a stdio MCP endpoint, plus generated skills. Generated with `toolsmith new`. `toolsmith check` reports one finding: C3.10, the reconciliation is stale at v1.7 (the later additions are v1.8 to v1.10). |
| docker-extras | `~/Code/docker-extras` (branch `main`) | GitHub: [procrastivity/docker-extras](https://github.com/procrastivity/docker-extras) | Go | none | none | v0.1.2 (2026-11-05) | Small `docker-*` developer utilities. Not a conformance claim: it reused toolsmith's Cobra CLI conventions as dogfood and omits the manifest and harness projection. `toolsmith check` reports seven findings: C1.1 (twice, `CGO_ENABLED`), C2.1 (no `.golangci.yml`), C3.1 (no `manifest --json`), C6.2 (`cliff.toml` tag pattern), and C6.5 (twice, CI and release do not run through `nix develop --command`). |
| toolsmith | this repo (branch `main`) | GitHub: [procrastivity/toolsmith](https://github.com/procrastivity/toolsmith) | Go | `toolsmith/v1` | 2 | v0.0.9 (2026-12-10) | Self-conversion, tracked as the `toolsmith-binary` Matter: the contract's first dogfood (T19). The Stage 7 adjudicated run found `toolsmith check` clean on this repo at `7b69b4a`, over the clauses that the checker audits (T24). Cutover deleted `contrib/check-contract`, `contrib/new-tool.sh`, and `contrib/parity-check`; the gate passed at the point of deletion ([evidence/2026-09-10-parity-final.md](evidence/2026-09-10-parity-final.md)). The Matter is not sealed. `toolsmith check` now reports one finding: C3.10, the reconciliation is stale at v1.2 (the current minor is v1.10). |
