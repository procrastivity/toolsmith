# Chassis errors, exit codes and terminal style

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

The chassis maps errors to exit codes (C2.4) and names each error with a dotted code under five prefixes (C2.5). This page records the two sanctioned extensions and why they exist. It also says how a verb styles its human text.

**Related Documents**:

- [ADR-0001](../decisions/0001-share-the-contract-not-a-library.md): every tool copies the chassis.
- [toolsmith check](check.md): the verdict code that `check` returns.

---

## Behavior

### `exitcode.Silent`

Former ID: T5.

`exitcode.Silent` is part of the chassis contract (C2.4). Ratified from ste9: a byte-parity verb cannot let the error renderer own its stderr.

### The `<verb>.findings-present` verdict code

Former ID: T26.

C2.5 sanctions exactly one error code outside its five prefixes: `<verb>.findings-present`, exit 1, for a verb whose run completed and whose own findings are the verdict (`doctor` under C4.7, `check` under T21). The findings stay on stdout as the payload, which C2.2 now names as its one exception (*contract-v1-2-reconcile step-05*). A verdict is not a failure of the verb, so no prefix names it. The form mirrors C2.4's one sanctioned extension, `exitcode.Silent`. Every existing tool already emits `doctor.findings-present`, so the additive form (v1.2) keeps them conformant with no cross-repo change (T2). Rejected: `validation.findings-present`, which bends a prefix wip uses 86 times for input checks, and forces a rename in every tool for no gain in meaning.

### Terminal style

`internal/textui` is the way for any verb, not only `doctor`, to style its human text. `iostreams.System` decides once what stdout can carry, and each verb gets the answer as `streams.Style`:

```go
line := streams.Style.Line(textui.Cell{{Text: "✓", Color: textui.Green}, {Text: " done"}})
_, err := fmt.Fprintln(streams.Out, line)
```

- `Line`, `Bold` and `Dim` style one line. Each span can have a color and a link. They replace characters that are not printable with a space (`Clean`), so text from another program cannot send an escape code.
- `RenderReadout` writes the text of `doctor`. It keeps the text of the caller as it is.
- The zero value of `Style` is plain, so a verb needs no terminal check of its own, and a test with buffers gets plain text.
- `StyleOf` holds the rules: `TERM=dumb` and `NO_COLOR` turn the color off, and `FORCE_HYPERLINK` overrides the links.
- JSON never goes through a `Style`.
- A color repeats what a word or a mark says. It is never the only sign.

The package has no module path in it, and it compiles with the standard library alone, so a tool copies the directory unchanged. Make a change to a shared file here first. A tool can add a file of its own to the package. toolsmith does not read the width of the terminal, so `Style.Width` is 0 (no limit). A tool that cuts text gives `StyleOf` the width in its own `iostreams`.

The style is optional: no contract clause asks for it.
