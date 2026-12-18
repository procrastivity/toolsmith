# Decisions

This folder holds the architecture decision records (ADRs) of this
project. Each ADR records one decision, with its context and its
consequences. Maintainers read them to learn why the project works this
way. Write an ADR when a choice is expensive to reverse. Do not edit an
accepted ADR: to change the decision, write a new ADR that supersedes it.

- [Tools share the contract, not a library](0001-share-the-contract-not-a-library.md)
- [Every conversion target becomes a Go binary](0002-every-target-is-a-go-binary.md)
- [The skeleton is a compiling Go module](0003-compiling-skeleton.md)
- [Drift vocabulary is the six states](0004-six-drift-states.md)
- [The manifest is the self-description and the stamp is install state](0005-manifest-and-stamp.md)
- [Port specs are committed in the repo](0006-port-specs-are-committed.md)
- [Reusable GitHub workflows are rejected for v1](0007-no-reusable-workflows.md)
- [The skeleton ships one worked harness target](0008-one-worked-harness-target.md)
- [Contract versioning](0009-contract-versioning.md)
- [Conformance is derived and the minor lives in the clause history](0010-derived-conformance.md)
- [The binary serves the contract, playbook and kit through toolsmith doc](0011-doc-verb.md)
- [The kind annotation carries the determinism axis alone](0012-kind-annotation-record.md)
- [Shapes are a contract concept](0013-shapes.md)
- [The plumbing namespace is the audience boundary](0014-plumbing-namespace.md)
- [Verb pairs and the alias-of manifest field](0015-verb-pairs.md)
- [Commit vendor/ and drop the vendorHash pin](0016-commit-vendor.md)
- [Nix installs the release binary from a generated stable branch](0017-stable-branch.md)
- [Component plans own complete files in shared roots](0018-component-ownership.md)
- [GitLab is a second forge for the release kit](0019-gitlab-forge.md)
- [Pin vendorHash again and stop committing vendor/](0020-pinned-vendor-hash.md)
