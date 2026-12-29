# Review the fleet

Use this page to answer three questions: which toolsmith-based tools are
checked out here, is each checkout current, and which feedback and backport
items need work. The review changes nothing. The owner chooses the work.

The page needs a toolsmith checkout with the tools checked out beside it.
`contrib/fleet-audit` is not in the binary.

## The prompt

Paste this into an agent session in the toolsmith checkout:

```text
Review the fleet. Follow `toolsmith doc playbook/fleet-review.md`, or
assets/playbook/fleet-review.md in this checkout. Audit every tool, private
ones included. Report undetected tools and stale checkouts, but do not pull.
Collect the feedback and backport items from each remote default branch, verify
each open item against the current code, merge duplicates, and explain each in
one plain sentence. Group them, recommend an order, then stop and let me choose.
Do not edit, commit or open anything before I choose.
```

## The review

1. **Audit.** Run this from the toolsmith checkout:

   ```sh
   nix develop --command contrib/fleet-audit --fetch --verbose
   ```

   `--fetch` updates remote-tracking refs only. `--verbose` adds the path of
   each tool and the evidence for each cell.

2. **Report what the audit cannot see.** List each error row. Then look at the
   sibling git repos that have no row. Report one that has a `.toolsmith/`
   folder, that has `"toolsmith/v<N>"` in `internal/manifest/` on any branch,
   or that has no default branch to read. Do not report a path in
   `fleet.ignore`. For each one, suggest `fleet.tools` or `fleet.ignore` in the
   owner's `config.yaml`. Do not edit that file.

3. **Report stale checkouts.** Read the `checkout` column: `-N` is behind, `+N`
   is ahead, `mN` and `?N` are changed and untracked files, and `(main -N)` is
   a stale local default branch. `contrib/fleet-audit --help` has the full key.
   Do not pull, switch or clean: another session can be using the checkout.

4. **Collect the items.** Read both notes files of each tool from its remote
   default branch, never from the working tree. Use the path and the branch
   that the audit shows:

   ```sh
   git -C <path> show origin/<branch>:.toolsmith/feedback.md
   git -C <path> show origin/<branch>:.toolsmith/backport.md
   ```

   Read a file even when its count is `0`, because the audit counts only
   headings of the form `**N. Title (Cx.y).**`. Include each item that has no
   status or a status that you cannot parse.

5. **Verify each item that is not landed or declined.** Written statuses go
   stale. Read the current default branch of toolsmith for a feedback item, and
   that of the tool for a backport item. Record the file, commit or PR that
   shows the item is open or done. Say so when you cannot tell.

6. **Merge duplicates.** Two tools often report the same gap. Keep one entry
   and name each source tool and item number.

7. **Explain and group.** Give each entry one plain sentence that a reader who
   has not seen the notes can understand. Put it in one group:

   - quick fix
   - needs an ADR
   - needs an owner decision
   - already done: the entry only needs to be removed.

8. **Recommend an order, then stop.** Give a reason for the order and name the
   entries that depend on each other. Wait for the owner to choose.

## After the owner chooses

- Make one Matter or one PR for each independent item. Keep dependent items
  together, or stack them.
- Change a sibling repo only through a worktree off its `origin/main` (or its
  other default branch) and a PR or MR. Do not edit its main checkout.
- When a change lands, remove the item from the notes file of the source tool,
  in the same way. Git history keeps it, so name the toolsmith or tool commit in
  the message. Do this in every source tool of a merged entry.
- Keep an item that the owner declines, with `Status: declined — <reason>`, so
  that nobody raises it again.
- Do not change the numbers of the other items, and do not use a removed number
  again: other files cite them. Write the next free number in the notes file.

## Private tools

The toolsmith repo is public. Never name a private tool, its host or its items
in toolsmith's code, docs, commits, branches, issues or PRs. Describe the gap
itself. Do not paste the audit output there. Private names stay in the session
and in the private tool's own repo.
