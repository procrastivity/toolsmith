# toolsmith overview

**Date**: 2026-12-18

**Status**: accepted

---

## System Context

### Overview

toolsmith is one Go binary and the files that it carries. Its `new` verb
instantiates the skeleton as a new tool, and its `check` verb audits a
tool repo against the mechanical clauses of the contract. The binary also
carries CONTRACT.md, the playbook and the handoff kit, so a conversion
needs no clone of this repo: `toolsmith doc` lists them, and
`toolsmith doc <name>` prints one
([ADR-0011](../decisions/0011-doc-verb.md)).

### External Dependencies

| System | Purpose | Protocol |
|---|---|---|
| git | `new` runs `git init` and the first commit | local command |
| The tool repo under audit | `check` reads its files and runs its manifest code | local files |

---

## Containers

### Container Descriptions

| Path | Purpose |
|---|---|
| [CONTRACT.md](../../CONTRACT.md) | The versioned cross-tool contract (normative). `contract.go` embeds it. |
| [TOOLS.md](../../TOOLS.md) | The fleet register: every public tool, its contract version, its status. |
| `assets/playbook/` | Intake, migrate, bootstrap, port-spec, parity-gate, new-harness-target, reconcile, release-and-hygiene, author-discovery, retrofit-discovery, fleet-review. |
| `assets/handoff-kit/` | Templates for a conversion that runs from its own planning sidecar ([The handoff kit](../specs/handoff-kit.md)). |
| `assets/_skeleton/` | A compiling Go module with `toolname` placeholders: the chassis, the manifest, one worked harness target and the hygiene files ([The skeleton](../specs/skeleton.md)). |
| `assets/_forge/` | Whole-file forge overlays that `new` lays over the skeleton. `github/` holds the CI workflows, the installer, the release and unstable drivers and their tests. `gitlab/` holds the same for GitLab, with `.gitlab-ci.yml` in place of the workflows, plus `README.md` and `docs/install.md` with GitLab URLs. |
| `cmd/toolsmith`, `internal/` | The binary. `internal/` is the chassis, kept equal to `assets/_skeleton/internal/` by the drift gate. |
| `drift/` | The drift gates that compare toolsmith with the skeleton. |
| `contrib/` | The release drivers and `fleet-audit` ([Fleet audit](../specs/fleet-audit.md)). |
| `evidence/` | Conformance runs and smoke-test records (C7.3). |
| `engineering/`, `docs/` | The engineering and user documentation. |

---

## Key Components

| Component | Purpose |
|---|---|
| `new` | Instantiates the skeleton and the forge overlay. |
| `check` | Audits the `[check]` clauses ([toolsmith check](../specs/check.md)). |
| `doc` | Serves the contract, the playbook and the kit. |
| `skeleton` | Prints one shipped skeleton file verbatim. |
| The asset chain | Resolves each asset from the override, the shipped share tree or the embedded copy ([Project-local assets](../specs/project-local-assets.md)). |

---

## Cross-Cutting Concerns

### Error Handling

Errors follow C2.4 and C2.5 ([Chassis errors, exit codes and terminal style](../specs/chassis.md)).

---

## Related Documents

- [toolsmith vision](../product/vision.md)
- [toolsmith CLI](../reference/cli.md)
- [Tech stack](../implementation/tech-stack.md)
