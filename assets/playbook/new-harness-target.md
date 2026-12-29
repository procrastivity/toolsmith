# Adding a harness target

The skeleton ships one worked exclusive-tree target (claude-code, T18). A target that needs complete files in a shared directory uses the component-plan path below; do not adapt the tree example by treating a shared parent as owned.

Generalized from wip's Devin handoff, which added a sixth target to a
tool that already had five.

---

## 1. Research first, and pin the facts

Do this before touching code, and write the answers down in the handoff
or the Matter document. A target added from half-remembered facts about
a harness gets rewritten.

| Question | Why it decides something |
|---|---|
| Which directory does the harness load from? | Use an exclusive tool-owned tree where the loader supports it; use an explicit file-set component where it requires direct shared-directory files. |
| Is there a per-project location too? | Ignore it. `<tool> install` is host-global. |
| What file does it want? | `SKILL.md` alone, or a skill directory plus a plugin descriptor. |
| Does it need a runtime shim? | Only for lifecycle hooks (C4.10), and the shim re-expresses no verbs. |
| Does it edit a foreign file? | Then it is a splice target (C4.8), not a plain projection. |
| What does the harness's own CLI report? | The live verification in step 4. |

Pin each fact to a **version** of the harness you probed, and date it.
Harness layouts move, and "settled 2026-08-28 against CLI 3000.6.2"
tells the next reader exactly how much to trust the row.

Two findings that look like blockers and are not:

- **Overlap with an existing target.** Several harnesses read each
  other's directories. Give each target its own ownership boundary. A shared parent is safe only with explicit complete-file ownership, not a whole-tree stamp.
- **The harness prefers another copy after install.** Record which base
  directory it reports, and move on. It is a finding, not a defect.

## 2. Write the package

Copy the closest existing target's package to
`internal/harness/<harness>/`, keeping its tests. For a legacy exclusive-tree target:

```go
const Name = "<harness>"
const SkillsDirEnv = "<TOOL>_<HARNESS>_SKILLS_DIR"  // test seam only (C2.6)

func SkillsDir() (string, error)
func InstallDir() (string, error)
func Available() bool                                 // root config dir exists
func Generate(manifest.Manifest) (map[string][]byte, error)
func Install(manifest.Manifest) (string, error)
func Uninstall() (string, error)
```

### Shared files or multiple roots

Register `{Name, Available, Plan}` instead of the legacy function set. `Plan(*manifest.Manifest) ([]harness.Component, error)` resolves every component's stable ID, `harness.Files` or `harness.Tree` kind, absolute root, and generated `Output`. A file-set component also declares `Allowed`: an explicit list of current and supported historical relative filenames. `Plan(nil)` resolves those same IDs, kinds, roots and scopes with nil output, without rendering. Uninstall uses the receipt's old members, not today's output.

For example, a generic target can return a `fragment` file-set component rooted at a loader's shared `config.d`, with `Allowed: []string{"mytool.yaml", "mytool-old.yaml"}` and output only for `mytool.yaml`, alongside a `reference` tree component rooted at `$XDG_DATA_HOME/mytool/reference`. Obtain the roots from the harness's real layout with normal XDG fallbacks. The target supplies content/location, not refusal policy or write loops. Shared support validates the entire plan, inspects it and executes the verb's accepted operation.

Keep retired names in `Allowed` while receipts containing them remain supported. Keep a retired component definition with empty non-nil output until its receipts no longer need support. Never populate scope from a receipt, scan shared neighbors for ownership, or make the shared parent a tree. Scope covers complete files, not YAML keys or text blocks; those remain splice targets. Overlapping destinations, traversal and destination/ancestor symlinks refuse, even with force.

To add a component in a later release, declare it in the plan as for a first install. A receipt from an earlier release does not name it, and the component owns nothing while none of its destinations hold content: its tree root is absent or empty, and no `Allowed` path of a file set exists. Doctor then reports the component `missing` and the target `stale` with `desired versus receipt: added`, and a plain `install` writes the component and adds it to the receipt (T45). When content is already at one of its destinations, the receipt is `incompatible`: install refuses, even with force, and the owner reconciles it manually. So give a new component destinations that no earlier release wrote. Moving an existing member into a new component is not an addition: that file exists, so the receipt is incompatible. Test the upgrade with a generated executable: install plan N, rebuild with plan N plus the component, then run doctor, install and doctor again.

Component receipts are private at `$XDG_STATE_HOME/<tool>/install/<harness>/.<tool>-manifest-stamp.json` (`~/.local/state` fallback). Their format is independent of the public manifest and legacy tree stamps. Root rebinding or invalid ownership requires manual reconciliation; force cannot guess old locations. Current content writes nothing, including on version-only changes and force.

Normal install refuses edits, missing stamped members and unowned destinations. `install <harness> --force` can overwrite desired regular files and remove supported receipted retired files, destroying edits; it never expands scope or traverses links. Uninstall has no force and checks every component before removing anything. It leaves shared roots and neighbors untouched. New names are installed before old names retire, so test that the loader tolerates temporary overlap before supporting a rename; otherwise define a target-specific transition.

After an interrupted mutation, inspect `doctor` and the private `pending.json`. Ordinary retries, including force, refuse pending work. Explicit `install <harness> --recover` or `uninstall <harness> --recover` resumes only that recorded verb after validating every affected member against recorded old/new content and current compiled scope. Use the original binary/inputs when output changed. Intervening edits require manual reconciliation, not repeated force. Do not delete pending evidence to turn partial output into an unowned fresh install. Same-tool/target operations use a local nonblocking lock; contention reports `refusal.target-busy`. This is not a multi-root atomic transaction or a lock against arbitrary external writers.

Rules the copy must keep:

- **Policy-free** (C4.3). The package renders and writes. Refusal,
  `--force`, and the current-tree check live in the verbs.
- **Generate only what the harness reads.** A `SKILL.md`-only harness
  gets no plugin descriptor.
- **`Available()` keys off the harness's root config directory**, not
  its skills subdirectory — a fresh install may not have created the
  latter yet.
- **Retire old files.** `Install` calls `harness.RemoveRetired` after it
  writes the new files and before it writes the stamp. Without that call, a
  release that drops a generated file leaves a stale tree `modified` (C4.6).
- **One judgment asset**, at
  `assets/templates/skills/<harness>/judgment.md`. Copy the nearest
  one and add at most a line about how this harness exposes the skill.
  Do not invent harness-specific cadence.

## 3. Wire it up

In the skeleton's layout, a new target touches four places:

1. `internal/harness/registry/registry.go` — one row in `All`. Every
   reader (install, uninstall, doctor, help text, unknown-harness
   errors) goes through this table, so there is no switch to update.
2. `assets/templates/skills/<harness>/judgment.md` — the new asset.
3. `internal/cli/e2e_test.go` — add the new `<TOOL>_<HARNESS>_SKILLS_DIR`
   seam to `hermeticEnv`'s list, then add a round-trip test.
4. The target's own package tests.

`doctor` shows one text row for each group of harnesses in the same state
(C4.7), so a new harness needs no text of its own. When one harness gets
more than one target, for example one for each skill, join them first: give
`readout.Harness` one entry for the harness, with the worst state, and a
`Label` such as `pi (2 of 6 skills)`. Set `Component` on each finding to the
name of its target, because each can have a file with the same name, such as
`SKILL.md`.

Keep the registry's existing order and append; the first row is the
tool's primary harness, and reordering rewrites every help string for
no gain.

**If the tool predates the registry table**, the same target also
touches per-verb switch statements, a per-harness doctor check, and
several expected-harness lists in tests. That duplication is a defect to
fix, not a pattern to follow — see wip's `.toolsmith/backport.md`.

## 4. Verify, live and in the suite

```
make check                       # suite green, including the new round trip
<tool> install <harness>
<harness-cli> <its skills list>  # the tool appears
<tool> doctor                    # clean
<tool> uninstall <harness>       # removes exactly the stamped tree
```

Then hand-edit one generated file and re-run install: it must refuse (C4.6). Use disposable HOME, XDG_CONFIG_HOME, XDG_DATA_HOME and XDG_STATE_HOME roots in executable tests, as well as every target seam. No real install is required to prove the generic lifecycle.

For component targets, exercise two apps in a populated shared directory, neighbor edits/removal, all six states and component summary precedence, no-write/version-only reinstall, added/retired/renamed members, components added in a later release, bounded force, no-force uninstall, invalid receipts/root bindings/symlinks, deterministic failures at mutation and receipt boundaries, explicit recovery with intervening edits, and same-target contention. Toolsmith's `internal/verbs/new/ownership_e2e_test.go` is the generated-executable worked example. A clean `toolsmith check` does not audit these filesystem semantics; keep executable evidence beside the target.

## 5. Stay in scope

A harness target is a projection. It is not the place to adopt the
harness's session model, its permission system, its conversation store,
or its hook vocabulary. Write the out-of-scope list into the handoff
before starting, and leave anything interesting you found as a recorded
finding.
