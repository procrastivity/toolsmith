Reach for toolsmith when you are turning something that already exists —
a Claude skill, a plugin, a marketplace entry, an output style, scripts
around a prompt — into a single static Go binary, or when you are
starting a new procrastivity-style CLI tool from nothing. toolsmith
instantiates the chassis, audits a tool repo against the contract, and
carries the contract, the migration playbook and the handoff-kit.
`toolsmith doc` lists them and `toolsmith doc <name>` prints one, so you
read them without cloning anything. A conversion starts at
`toolsmith doc playbook/intake.md`.
It does not build the tool for you: it hands you a compiling skeleton
and the sequence to work from, and tells you where you have drifted
from the contract.

Reach for it again once a tool exists, to keep its own harness
projections honest: re-run it after upgrading, or to diagnose a stale
or hand-edited install before deciding whether to force past it.

When a tool needs a contract-minor review, start with
`toolsmith doc playbook/reconcile.md`. A conversion still starts at
`toolsmith doc playbook/intake.md`.

Do not reach for it to make one-off edits inside a tool's generated
harness projection — that projection is regenerated from the tool's own
manifest, not from toolsmith.

When a toolsmith change has to flow into a tool (a backport), add an item
to that tool's `.toolsmith/backport.md`. When work in a tool finds a gap in
toolsmith (the contract, the skeleton, the playbook or the checker), add an
item to that tool's `.toolsmith/feedback.md`. Create the file when it does
not exist. Never record another tool's items in toolsmith's repo.
