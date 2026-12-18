# Migrate — an existing tool becomes a Go binary

Entry condition: `playbook/intake.md` produced an intake sheet. You know
the shape, the planned verb surface, which parts are oracles, and which
questions the owner still owes you.

The sequence below is proven twice: wip (evidence-only posture, orphan
branch, sixteen Matters) and ste9 (oracle posture, byte-parity linter,
splice installer). Stages are ordered by what they unblock, not by
importance. Nothing here forbids running two stages at once — stage 5
and stage 6 are meant to overlap.

---

## Stage 0 — decide the entry posture (before any code moves)

Two calls, both from intake, both written down:

- **Oracle or evidence-only**, per part (intake step 3). This decides
  whether stage 4 carries a parity gate at all.
- **Where the old line lives during the conversion.** The default is:
  the old implementation stays installed and keeps working. It is not
  a branch you abandon; it is the thing the user reaches for until the
  new one is better.

## Stage 1 — settle packaging and placement before writing verbs

Read CONTRACT.md end to end (`toolsmith doc CONTRACT.md`) and record the
tool-specific answers it leaves open:

- module path and binary name;
- the error package name (`<tool>err`) and env prefix (`<TOOL>_`);
- harnesses for v1 (default: claude-code only — the rest are backlog);
- assets: what ships, what is encumbered (C5.4), what must be
  materialized as real files (C4.9);
- splice targets and lifecycle hooks, if intake found any (C4.8, C4.10);
- ownership boundaries: exclusive trees versus enumerated complete files in shared roots, mixed locations, supported historical names, and whether the loader tolerates temporary old/new-name overlap (C4.8);
- state, if there is any that is neither config nor asset.

Settle the existing flat verb surface now, before Stage 4 ports it. First
decide whether this tool adopts the C8.3 `plumbing` boundary: a tool that
ships shapes must draw it; for a shape-free existing tool, adoption is the
owner's decision, not an automatic consequence of migration. If the
boundary stands, answer for each verb: does a human type it unprompted;
does a skill or script call it for its own operation; and, if both, is
the deliverable the same? Keep human-only verbs at the top level, put
automation-only verbs under `plumbing`, and do not demote a human verb
just because its kind is `plumbing` (C3.2 and C8.3 describe different
axes). When both audiences need it, use an alias pair for the same
deliverable or a split pair for different deliverables (C8.5). Record
the chosen qualified plumbing spellings in the sidecar and preserve them
in skill/script call sites.

For an **alias pair**, register one implementation through one
constructor in both trees. Each spelling remains a full manifest leaf:
check its flags, usage, schema, and kind independently. Only the
porcelain row carries `alias-of: "plumbing <verb>"`; the canonical row
does not (C3.9). Pin stdout, stderr, and exit-code equality under both
spellings, allow help to differ only in its command path, and require
failure diagnostics to name the canonical plumbing spelling (C8.5).

For a **split pair**, make the top-level member the finished,
human-sized deliverable and the plumbing member its deterministic
substrate with the full audit contract. The human outputs should differ
by design; `--json` remains one contract and must be byte-identical
across both members. Neither manifest row carries `alias-of` (C3.9,
C8.5). Check projection against C4.3's exact set: verbs that are both
inside the `plumbing` namespace and of `plumbing` kind; an alias reaches
the projection through its canonical member. Help listing and
projection are not execution gates — both spellings of a pair execute.

Use shipped implementations, not old design notes, as examples:

- At wip's pinned [D112 adoption](https://github.com/procrastivity/wip/commit/ccd9a7a41e1a546fed7977f4c3938cf0aff87db3), `wip next` aliases
  `wip plumbing next`, while `wip status` is a split pair. A separate
  [diagnostic fix](https://github.com/procrastivity/wip/commit/02072638f293c21211f3f0b3945b4279ebda9a6a) canonicalizes alias failure
  diagnostics. Treat these as pinned default-path evidence, not a claim
  about every current profile: wip's `ExperimentalWipdProfile` status
  route is porcelain-only, so do not infer universal `--json` parity
  from the earlier split-pair example.
- The shipped [clast adoption](https://github.com/procrastivity/clast/commit/ecd33a828883a7e6148984ed9bc528fd9e485710) adds `whereami`,
  `projects`, and `clones` aliases. Its pair test compares matching
  manifest declarations and stdout/stderr/exit codes for seeded `--json`
  invocations; it does not establish canonical failure diagnostics. Its
  `Projectable` predicate filters by namespace prefix alone; the test has
  no in-namespace non-plumbing-kind case to check C4.3's conjunction. Use
  it as an adoption example, not proof of full conformance.

These answers belong in the conversion's sidecar, not in your head — see
`handoff-kit/`. A conversion that skips the sidecar re-derives its own
decisions three sessions later.

## Stage 2 — cut the branch, leave the old line running

Cut an **orphan branch** in the existing repo (wip's H2). The new line
gets fresh history and conventional commits from commit one (C6.6); the
default branch keeps serving the old implementation until cutover.

Why an orphan branch and not a new repo: the tool keeps one name, one
issue history, and one release stream. Why not a feature branch: the new
history is not a continuation of the old one, and a merge base you never
intend to merge across is a lie that git will keep asking you about.

Record the cutover as a **deferred backlog entry** now, so nobody treats
the branch flip as an implicit stage 7 deliverable.

**When there is no old line to keep running.** All of the above assumes
the old implementation is a separately installable thing — a package, a
service, an existing binary — that users keep reaching for on the
default branch while the new line grows on its own history. That does
not hold when the old line is a script, or a handful of scripts, living
in the same worktree as everything else with no install path of its
own: there is nothing to keep serving users, because there was never a
separate thing to stop installing. An orphan branch buys nothing there —
it manufactures a default-branch split between two things that were
never actually parallel-installable — so build the new tree on the
existing default branch instead. Say so as a decision, not a skip: write
one line in the sidecar recording that Stage 2 does not apply as a
separate deliverable and why, so nobody reading the history mistakes the
absence of an orphan branch for a step that got missed. The old scripts
stay in the worktree, unmodified, until cutover (Stage 7) removes them;
their presence does not block the new line landing beside them.

## Stage 3 — chassis first, from the skeleton

```
toolsmith new <tool> --dir <path-to-worktree>
```

With an explicit name and `--dir`, `new` **refuses a target directory that
already exists** (exit 3). Zero-argument `toolsmith new` can bootstrap a
mostly-bare current directory in place, but it refuses a pre-existing
`go.mod` or conflicting skeleton code and tooling paths. Those conflicts
are common in a conversion: the tool being ported already has a repo.
If the checkout basename differs from the intended CLI name, use
`toolsmith new --name <tool>` inside it; `--name` cannot accompany a positional
name or `--dir`. Names such as `docker-extras` are valid; Go/Nix identifiers
omit the hyphen (`dockerextras`) and environment prefixes use underscores
(`DOCKER_EXTRAS`).
Point `--dir` at a directory that does
not exist yet (a scratch path outside the target repo) and add
`--no-git`, which skips the verb's own `git init` and first commit — you
do not want a second, disconnected history competing with the repo you
are converting into. Then move the generated tree's contents into the
existing repo by hand and let that repo's own history take the commit.
If the repo lives on GitLab, add `--forge gitlab --module
<host>/<group>[/<subgroup>]/<project>` to the command (`--module` is
required with it), so the scratch tree holds `.gitlab-ci.yml` and the
GitLab release kit.
This is the same scratch-then-move path toolsmith's own `smoke` target
uses to instantiate the skeleton without writing into the live tree
(`toolsmith new aardvark --dir tmp/smoke --no-git`). The smoke tool is named
`aardvark` so its `<name>err` import sorts early, which exposes import-order
bugs that a late-sorting name would hide from gofumpt.

Then work the checklist the verb prints:

- **Run `make deps`.** It runs `go mod tidy` and pins `flake.nix`'s
  `vendorHash` automatically. Repeat after dependency changes and commit
  the updated files; do not commit `vendor/` (T44).
- **Fill every `TODO(<tool>)` marker.** The skeleton ships them exactly
  where a human must decide something: the root command's one-line
  summary, the README, the flake description, the judgment asset, the
  skill description.

Stop when `make check` is green and `<tool> version`, `<tool> manifest
--json`, `<tool> install claude-code`, `<tool> doctor` all work with an
empty verb surface. That is a working tool with nothing to do yet, and
it is the correct place to be.

## Stage 4 — port the verbs, one at a time

For every part intake marked **oracle**:

1. Write the port spec first (`playbook/port-spec.md`). It lives at
   `docs/<matter>/port-spec.md` (in a tool with an `engineering/` track,
   `engineering/implementation/<matter>-port-spec.md`), committed, with
   numbered sections that code comments cite (C7.2).
2. Stand up the parity gate before the second verb lands
   (`playbook/parity-gate.md`). A gate written after the port is a test
   of what you built, not of what you promised.
3. Port behavior, not structure. The Go package layout follows the
   contract (C1.4), never the old file layout.

For every part marked **evidence-only**: design fresh against the
contract, and consult the old implementation only for the "feel
signals" intake recorded (verb names, lint posture, dev-loop verbs).

Two recurring traps:

- **stdout ownership.** A verb whose output bytes are under a parity
  contract cannot let the error renderer write to its stderr. That is
  what `exitcode.Silent` is for (C2.4). Decide per verb, at port time.
- **Kind annotation.** Every verb ends its constructor with
  `surface.Annotate(cmd, surface.<Kind>)` (C3.2). The manifest walk
  hard-errors without it, so this fails loudly — but it fails at
  runtime, so run `<tool> manifest --json` after every verb lands.

## Stage 5 — let the manifest populate

The manifest is not a stage. It is a consequence: it grows as verbs
register, and most of the time it needs no work beyond the annotation
each verb already carries. Check it after each verb (`<tool> manifest
--json`).

Once the verb surface is complete, audit the manifest against
CONTRACT.md's C3 clauses one by one — do not stop at eyeballing the
running output after each verb. A glance after each verb catches a
missing annotation; it will not catch an asset walk that silently
excludes a whole class of file, or a shape the manifest has no field for
at all. Expect a verb that introduces a new *kind* of thing to
describe — a written payload where every prior verb only printed to
stdout, a positional argument that carries meaning, a registered
backend — to expose exactly that kind of gap in the walk or the manifest
shape. Finding one is this stage's deliverable, not a sign the port went
wrong: the manifest walk was written against the verbs that existed
before this one, and a verb that changes what there is to describe is
supposed to outrun it.

## Stage 6 — the install target, late and in parallel

Start the harness projection once the verb surface is roughly the shape
it will ship in, and run it alongside the remaining verbs. It needs only
the chassis (C4), so it is never blocked on the port finishing.

The skeleton's claude-code target is already worked; what you write is
the judgment prose (`assets/templates/skills/claude-code/judgment.md`)
and the skill description. Both are the only hand-authored strings in
the generated tree (C4.4). Say when to reach for the tool, not what its
verbs are — the verb table is generated.

Extra harnesses: `playbook/new-harness-target.md`, one sitting each.
Splice targets, emit-only targets, and per-target variants (C4.8) get
byte-golden tests and a one-time backup, without exception.

For direct shared-directory files or mixed roots, follow that guide's component-plan path instead of extending `InstallDir` with `..` members or stamping a shared parent. One plan supplies install, doctor and receipt-based uninstall; private versioned XDG_STATE receipts and pending operations stay outside loader inputs. Supported historical scope is compiled, never inferred from old receipts. Preserve the old installer until its actual ownership and retirement procedure is understood; adopting the new path does not migrate old stamps automatically. Prove neighbor independence, scoped force, interrupted first installs/upgrades/removals and explicit recovery through generated executables in disposable HOME/XDG roots. Generic support adds no package manager, native service, reload or account prerequisite.

## Stage 7 — cutover, as a judgment call

The criterion is **"the new one is the one I reach for,"** never a
parity checklist and never a feature count. Parity gates tell you the
port is faithful; they do not tell you the tool is better.

When it is time, identify `<old-default>` (the current default-branch
name) and `<new-line>` (the temporary branch holding the new implementation).
Freeze branch writes for the cutover and capture the commit OIDs of both
tips before changing refs. Record the provider's current default branch
and remote HEAD, and inventory the remote refs so the cutover has a
known before-state. Refuse to proceed if `<old-default>-final` already
exists; decide its disposition explicitly rather than overwriting it.

Before renaming anything, audit metadata and consumers tied to branch
names: branch protections and rulesets, required checks, open PR bases
and heads, draft releases, Pages source, CI and release branch filters,
raw-file links, and GitHub Actions consumers that check out a named
branch. Record which settings the host carries across a rename and
which must be recreated or updated. Do not assume that redirects preserve
every consumer. In particular, GitHub documents that a renamed PR head
branch closes its open PR, while raw URLs, pulls by the old name, and
Action consumers do not follow the rename; resolve or knowingly
disposition affected PRs and consumers before cutover. See [GitHub's
branch rename guidance](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-branches-in-your-repository/renaming-a-branch).

Preserve the old tip before moving the new line into the stable name.
The exact ref operations depend on whether `<new-line>` has already been
pushed:

- **`<new-line>` is already pushed.** Use the hosting provider's
  branch-rename operation to rename the old default branch
  `<old-default>` to `<old-default>-final`; then rename the pushed
  `<new-line>` branch to `<old-default>`. A provider-side rename of an
  already-pushed branch is important: it allows the provider to apply
  its branch-rename behavior, which a local `git branch -m` cannot do.
- **`<new-line>` is unpushed.** Preserve the old remote branch as
  `<old-default>-final` first using the provider's rename (or an
  equivalent deliberate ref operation that preserves the captured old
  OID); then rename the local `<new-line>` branch to `<old-default>` and
  push it to `origin/<old-default>`. Do not push it under a temporary
  remote name merely to rename it afterward.

After either path, explicitly set the repository's default branch back
to `<old-default>`. Do not leave the repository default at
`<new-line>` or `<old-default>-final`, and do not treat changing the
provider default as a substitute for moving the branch tips. Verify the
new-line OID is now at `origin/<old-default>` and the captured old OID
is at `origin/<old-default>-final` before cleaning up the temporary
remote ref. A provider-side rename may already have removed that ref;
otherwise delete only the temporary ref after both OID checks pass.
Verify it is absent afterward. Never discard or force-overwrite either
captured tip.

Repair the working clone explicitly; a branch rename does not repair
its tracking configuration. Fetch and prune, rename/create the two
local branches as `<old-default>` and `<old-default>-final`, set each
branch's upstream to its matching remote branch, and refresh
`origin/HEAD` to `origin/<old-default>`. Check the resulting branch
configuration rather than assuming it followed the rename. The clast
cutover is the precedent: it ended with `main` on the Go line,
`bash-final` on the retired line, and `origin/HEAD -> origin/main`, but
the local `bash-final` still tracked `origin/main` until its upstream
was repaired. A successful rename alone can therefore leave a
misleading, stale upstream.

Existing clones need deliberate recovery. Fetch the renamed refs and
inspect the local and remote OIDs first; because the new default line
has unrelated orphan history, do not pull, merge, or rebase it into the
old line. Preserve any local-only work on a separately named branch or
backup ref. Then move the old local default branch to
`<old-default>-final` (or recreate it from `origin/<old-default>-final`),
replace/recreate the local `<old-default>` from `origin/<old-default>`,
set both upstreams explicitly, and update `origin/HEAD`. If local
history cannot be safely reconciled, make a fresh clone after preserving
local-only commits; never resolve this situation with `--allow-unrelated-histories`.

Re-audit and disposition the host metadata and consumers after the
swap. Ensure protections/rulesets and required checks protect the new
`<old-default>` branch, not just the old implementation now at
`<old-default>-final`. Confirm PR bases/heads and draft releases remain
valid or have been recreated, Pages still publishes from the intended
source, CI/release branch filters target the preserved name, and raw
links and branch-based Action consumers have been updated or knowingly
accepted. Consumers that depend on the old default-branch name should
continue to find the new implementation under that same name.

Verify the finished cutover using recorded OIDs, not branch names
alone:

- `origin/<old-default>` resolves to the captured new-line OID and
  `origin/<old-default>-final` resolves to the captured old-line OID;
- the provider reports `<old-default>` as the default, and the remote
  HEAD is `origin/<old-default>`;
- a fresh clone checks out `<old-default>` at the new-line OID;
- in the repaired working clone, both local branches have matching
  same-named upstreams, and `origin/HEAD` points at
  `origin/<old-default>`;
- the old tip remains reachable at `<old-default>-final`, the
  temporary `<new-line>` remote ref is absent, and the consumer audit
  confirms continuity for the preserved default name.

Then:

1. uninstall the old line's harness integration by its own uninstaller,
   then `<tool> install <harness>` for each target;
2. delete the oracle and the parity gate in the same commit, and say in
   the message that the gate passed at the point of deletion;
3. remove the old install machinery (install.sh, marketplace entry,
   plugin.json) — it is replaced, not ported (intake step 1).

## Stage 8 — reconcile and register

The last step of every conversion:

Read `toolsmith doc playbook/reconcile.md` for the clause-by-clause review,
evidence, divergence dispositions, and the ordering required before updating
`contractReconciledMinor`. This procedure also applies to existing tools
outside a conversion.

- run `toolsmith check <repo>` and clear the findings, or record
  why a finding stands;
- re-read CONTRACT.md against what you actually built, and record each
  divergence as an implementation-forced note in
  `docs/<matter>/decisions.md` (in a tool with an `engineering/` track,
  `engineering/implementation/<matter>-decisions.md`) (C7.1), with the
  contract minor you read
  against;
- if the conversion taught the contract something new, that is a
  decision (an ADR) in toolsmith plus a clause — not a comment in your
  repo (README, "Evolving the conventions");
- if the conversion met a gap in toolsmith itself (contract, skeleton,
  playbook or checker) that is not yet a decision, record it in the tool's
  `.toolsmith/feedback.md`, not in toolsmith's repo;
- add the tool to toolsmith's TOOLS.md with its contract version;
- write `evidence/` records for the parity gate's final run and the
  conformance run (C7.3).
