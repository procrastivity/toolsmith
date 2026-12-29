# Decisions

This folder holds the architecture decision records (ADRs) of this
project. Each ADR records one decision, with its context and its
consequences. Maintainers read them to learn why the project works this
way. Write an ADR when a choice is expensive to reverse. Do not edit an
accepted ADR: to change the decision, write a new ADR that supersedes it.

- [ADR-0001: Tools share the contract, not a library](0001-share-the-contract-not-a-library.md)
- [ADR-0002: Every conversion target becomes a Go binary](0002-every-target-is-a-go-binary.md)
- [ADR-0003: The skeleton is a compiling Go module](0003-compiling-skeleton.md)
- [ADR-0004: Drift vocabulary is the six states](0004-six-drift-states.md)
- [ADR-0005: The manifest is the self-description and the stamp is install state](0005-manifest-and-stamp.md)
- [ADR-0006: Port specs are committed in the repo](0006-port-specs-are-committed.md)
- [ADR-0007: Reusable GitHub workflows are rejected for v1](0007-no-reusable-workflows.md)
- [ADR-0008: The skeleton ships one worked harness target](0008-one-worked-harness-target.md)
- [ADR-0009: Contract versioning](0009-contract-versioning.md)
- [ADR-0010: Conformance is derived and the minor lives in the clause history](0010-derived-conformance.md)
- [ADR-0011: The binary serves the contract, playbook and kit through toolsmith doc](0011-doc-verb.md)
- [ADR-0012: The kind annotation carries the determinism axis alone](0012-kind-annotation-record.md)
- [ADR-0013: Shapes are a contract concept](0013-shapes.md)
- [ADR-0014: The plumbing namespace is the audience boundary](0014-plumbing-namespace.md)
- [ADR-0015: Verb pairs and the alias-of manifest field](0015-verb-pairs.md)
- [ADR-0016: Commit vendor/ and drop the vendorHash pin](0016-commit-vendor.md)
- [ADR-0017: Nix installs the release binary from a generated stable branch](0017-stable-branch.md)
- [ADR-0018: Component plans own complete files in shared roots](0018-component-ownership.md)
- [ADR-0019: GitLab is a second forge for the release kit](0019-gitlab-forge.md)
- [ADR-0020: Pin vendorHash again and stop committing vendor/](0020-pinned-vendor-hash.md)
- [ADR-0021: Toolsmith's design records live in the engineering track](0021-engineering-track-records.md)
- [ADR-0022: The skeleton flakes ship a Home Manager module](0022-home-manager-module.md)
- [ADR-0023: Toolsmith concepts live under a reserved `plumbing toolsmith` group](0023-toolsmith-concepts-live-under-a-reserved-plumbing-toolsmith-group.md)
- [ADR-0024: The text of doctor groups findings by harness](0024-the-text-of-doctor-groups-findings-by-harness.md)
