# ADR-0024: The text of doctor groups findings by harness

**Status**: accepted

**Date**: 2026-12-29

**Decision-Makers**: the toolsmith owner.

## Context

C4.7 makes `doctor` exhaustive: it reports every instance of a condition,
as flat `{code, message}` findings. The text output of the skeleton prints
one line for each target and one line for each finding.

That text becomes too long when a tool has many targets. One downstream
tool has six skills in each of three harnesses. After an upgrade, its
`doctor` printed 36 lines: 18 states and 18 findings. The one useful fact
was "run `<tool> install`". The findings were also hard to tell apart,
because each one named only `SKILL.md`.

Two downstream tools solved this with the same `internal/readout` package.
It prints the same state in one row, with one `fix:` line. They proposed it
for the skeleton. Three questions are for the contract:

1. May the text group the findings, when `--json` has each one?
2. May a finding have more fields than `code` and `message`?
3. Must the command after `fix:` always repair the target?

The third question is about the truth of the output. For a tree target,
`install` writes the generated files and deletes nothing. A file that a new
release no longer generates stays on disk, so a plain `install` of a
`stale` tree leaves it `modified`. A file that a person added keeps the
tree `modified` after `install --force`.

## Decision

1. `doctor --json` stays exhaustive: one flat finding for each instance.
   The text may group findings and targets, and may leave out finding
   codes, file names and healthy directories.
2. The text must still show each target that is not healthy, with its
   state, and each finding that fails the run. A finding that belongs to no
   target gets a row of its own.
3. A finding may carry the optional fields `harness`, `component`, `paths`
   and `fix`. `code` and `message` stay required, and keep their meaning.
4. A `fix`, in the text or in `--json`, must repair the whole target when
   the person follows it. When a command alone does not, the fix also names
   what the person must do by hand. When nothing works, there is no fix.
5. The `install` of a tree target may remove a retired file: one that the
   stamp lists, that the new output does not contain, and whose content
   still matches the checksum in the stamp. It removes nothing else. So a
   plain `install` repairs each `stale` tree.
6. The skeleton and toolsmith do all of this. This is contract v1.13
   (C4.6 and C4.7 amended). It is additive: a tool that prints one line for
   each finding conforms with no change.

## Consequences

### Positive

- After an upgrade, a person reads one row and one command.
- A reader of `--json` can join a finding to its harness and its files
  without a parse of the message.
- An upgrade that drops a generated file no longer leaves the tree
  `modified`.

### Negative

- The text is no longer a complete record. A person who wants each file
  must use `--json`.
- A script that reads the old text breaks. `--json` is the stable form.
- `install` now deletes files in a tree target, within the limit of
  decision 5.
- Each tool copies one more package (ADR-0001).

### Neutral

- The states, the finding codes and the exit codes do not change.
- A component target already retires its verified old members (C4.8).

---

## Notes

Rejected:

- Keep one line for each finding, and add a summary at the end. The one
  useful line is then still under all the others.
- Group the findings in `--json` too. Other programs read it, and C4.7's
  flat list is what makes it easy to filter.
- Let `install --force` replace the whole tree. It would make each fix one
  command, but it would delete files that a person added. Today `--force`
  destroys edits to generated files only, and its refusal text says so.
- Print the `fix` without the promise of decision 4. A command that leaves
  the same state after it runs is worse than no command.

- Related to [ADR-0004](0004-six-drift-states.md) and
  [ADR-0018](0018-component-ownership.md).

## Amendments
