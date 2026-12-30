# toolsmith CLI

**Date**: 2026-12-18

---

## Synopsis

```
toolsmith [--json] [--project-root PATH] [-v] <command> [options] [arguments]
```

---

## Global Options

| Option | Short | Description | Default |
|--------|-------|-------------|---------|
| `--json` | | Emit the success payload as one JSON value. | `false` |
| `--project-root` | | Select the project root for runtime asset reads ([Project-local assets](../specs/project-local-assets.md)). | none |
| `--verbose` | `-v` | Write extra diagnostic lines on stderr. | `false` |
| `--help` | `-h` | Show help. | - |

---

## Commands

### `new`

Instantiates the chassis skeleton as a new tool. Names use lowercase ASCII
letters and digits in hyphen-separated segments, and start with a letter
(no leading, trailing or repeated hyphens). For `docker-extras`, the
executable, the module default, the config and share paths and the
harness artifacts keep the hyphen. Go package and Nix binding identifiers
use `dockerextras`, and environment variables use `DOCKER_EXTRAS`.

With no positional name, `new` works in place in the current directory,
and uses its basename as the tool name unless `--name` overrides it.
`--name` cannot be combined with a positional name or `--dir`. In-place
mode leaves an existing `README.md`, `.gitignore` and `LICENSE` untouched,
and refuses every other skeleton path collision before it writes. It does
not initialize Git, stage or commit.

**Usage**:

```
toolsmith new [name] [flags]
```

**Options**:

| Option | Short | Description | Default |
|---|---|---|---|
| `--dir` | | Where to create the tool. | `./<name>` |
| `--forge` | | `github` or `gitlab`. | `github` |
| `--module` | | Go module path. Required with `--forge gitlab`, as `<host>/<group>[/<subgroup>]/<project>`; the web URL is `https://<module>`. `new` refuses a `github.com` module and a module with a port for GitLab. | `github.com/procrastivity/<name>` |
| `--name` | | Tool name for in-place mode. | the directory basename |
| `--no-git` | | Skip `git init` and the first commit. | `false` |

A GitLab tool gets `.gitlab-ci.yml` in place of `.github/workflows/`,
GitLab URLs in the installer and README, and a checklist block for the
one-time project setup.

**Examples**:

```
toolsmith new clast --dir ~/Code/clast-go
cd ~/Code/clast && toolsmith new
cd ~/Code/LDS && toolsmith new --name lds
toolsmith new tool --forge gitlab --module gitlab.example.com/team/tool
```

---

### `check`

Audits a tool repo against the `[check]`-marked clauses of CONTRACT.md.
It prints every failing clause, one `<clause>: <message>` line each. It
does not audit C4 runtime ownership or recovery. See
[toolsmith check](../specs/check.md).

**Usage**:

```
toolsmith check [path]
```

| Argument | Description |
|---|---|
| `path` | The repo to audit. Default: the current directory. |

---

### `doc`

With no argument, lists the doc names (the contract, the playbook and the
handoff kit), one per line. With one name, prints that file verbatim.

**Usage**:

```
toolsmith doc [name]
```

**Examples**:

```
toolsmith doc
toolsmith doc playbook/intake.md
```

---

### `skeleton`

Prints the bytes of one shipped skeleton file, covered by the `sha256` of
its manifest entry, from the installed asset tree or the embedded copy. It
ignores project and XDG overrides and keeps the `toolname` placeholders.
Use an exact `_skeleton/` path from `toolsmith manifest --json`. With
`--json`, the output has `path`, `source` and `content`.

**Usage**:

```
toolsmith skeleton <_skeleton/path>
```

**Examples**:

```
toolsmith skeleton _skeleton/Makefile | diff - Makefile
```

---

### `manifest`

Prints toolsmith's machine-readable self-description: verbs, kinds and
shipped assets ([The manifest](../specs/manifest.md)).

---

### `install`

Renders toolsmith's self-projection and installs it into an agent
harness. With no harness name, it installs into every harness that it
detects. It refuses to overwrite a hand-edited or unstamped target unless
`--force`.

**Usage**:

```
toolsmith install [harness] [--force] [--recover]
```

---

### `uninstall`

Removes a previously installed harness self-projection.

**Usage**:

```
toolsmith uninstall <harness> [--recover]
```

---

### `doctor`

Diagnoses this host's toolsmith installation and reports stale or drifted
projections.

The text groups the harnesses by state, one row for each group. A row that
needs action has a `fix:` line that repairs it. `--json` lists each target and
each finding, with the optional fields `harness`, `component`, `paths` and
`fix`. A script must read `--json`, not the text
([ADR-0024](../decisions/0024-the-text-of-doctor-groups-findings-by-harness.md)).

When stdout is a terminal, the text has light styling: a color for each mark
that needs one, bold headings, dim notes and blue `fix:` lines. There is no
styling when `TERM` is `dumb`, or when `NO_COLOR` has a value that is not empty.
Output to a pipe or a file is plain text, and `--json` never has a color
([Terminal style](../specs/chassis.md#terminal-style)).

---

### `version`

Prints the version, the commit and the build date.

---

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | A failure that the verb raises, including a verdict such as `check.findings-present` |
| `2` | Invalid flags or arguments |
| `3` | A refusal |
| `4` | An internal error |

---

## See Also

- [toolsmith commands](../../docs/reference/commands.md), the user summary.
- [Chassis errors, exit codes and terminal style](../specs/chassis.md).
