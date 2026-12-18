# Tech stack

**Date**: 2026-12-18

**Status**: accepted

---

toolsmith is a Go module, built and tested in a Nix dev shell. This page
gives the development setup and the `make` targets.

---

## Stack Overview

- Go, built with `CGO_ENABLED=0` everywhere (C1.1).
- A Nix flake for the dev shell and the package. The flake pins
  `vendorHash` ([ADR-0020](../decisions/0020-pinned-vendor-hash.md)).
- pre-commit hooks, golangci-lint, gofumpt and shellcheck.
- git-cliff for the changelog and the release notes.

---

## Scaffolding Instructions

Enter the dev shell first:

```
nix develop            # or: direnv allow
```

### Step 1: Install the hooks

```
make hooks             # pre-commit, both stages (C6.6)
```

### Step 2: Build and Verify

```
make build             # bin/toolsmith
make check             # lint, test, and the skeleton smoke test
```

---

## Testing Strategy

### Unit Tests

| Target | What it runs |
|---|---|
| `make lint` | shellcheck on every shell script, and golangci-lint. |
| `make test` | `go test ./...`. |
| `make race` | `go test -race ./...` with cgo on. |
| `make check` | `lint` and `test`, then `smoke`. |

### Integration Tests

`make smoke` builds the binary, instantiates the skeleton as `aardvark`
in `tmp/smoke` with an empty `XDG_CONFIG_HOME`, and runs `make lint`,
`go build`, `go vet` and `go test` in it. The drift gates in `drift/`
compare toolsmith with the skeleton.

### Other targets

| Target | What it does |
|---|---|
| `make fmt` | `gofumpt -w .` |
| `make deps` | `go mod tidy`, then `contrib/update-vendor-hash`. |
| `make cross-compile` | Builds the darwin/arm64 and linux/amd64 binaries in `dist/`. |
| `make changelog` | Writes `dist/CHANGELOG.md` (C6.3: never committed). |
| `make release-notes TAG=vX.Y.Z` | Writes `dist/RELEASE_NOTES.md` for one tag. |

---

## Related Documents

- [toolsmith overview](../architecture/overview.md)
- [The release kit](../specs/release-kit.md)
