---
name: write-task
description: Use when creating, splitting, rewriting or reviewing a tracker item, including a bug, a task, a story or an epic. Writes the item in the internal tracker model (title, body, type, labels, parent, depends_on, state/stage) and creates it through scripts/beads.sh only.
---

# Write a tracker item

Write the item in the internal model: `title`, `body`, `type`, `labels`, `parent`, `depends_on`, and `state` (its `stage` in the factory's flow).
Use tracker-agnostic wording.
Keep tracker mechanics in `scripts/beads.sh` and in the factory adapter.
Setup, sync, the SSH agent and the lifecycle live in `docs/2-engineering/task-tracker.md`.
Read that page before first use.
Do not repeat it here.

## 1. Search first, verify claims

- Search existing items before creating one.
- Use `scripts/beads.sh list` and `scripts/beads.sh show`.
- Reuse an existing item when it covers the request.
- Change the existing item instead of filing a duplicate.
- Verify every claim before writing it.
- Read the code the claim names.
- Run the command the claim cites.
- Fix the claim when the evidence disagrees.
- Do not write an operator name, a home path or an unfixed security finding in an item.
- The tracker repository is public.

## 2. Split rules

- Split when parts can land in separate pull requests.
- Split when a person must decide before work can start.
- Split when a person must try something by hand.
- Keep one item when parts must land together.
- Give each split part its own title and its own acceptance criteria.
- Link split parts with `depends_on` and `parent` as §7 requires.

## 3. Body template

Use these sections, in this order.
Mark required sections as required.
Omit a section only when its condition does not apply.

1. `## Why` (required).
   State the problem and what changes when the work lands.
2. `## Steps to Reproduce` (bugs only).
   Give the steps that show the fault, in order.
3. `## Design`.
   State how the work is done.
   Mark the design as open to change.
   Keep design separate from acceptance criteria.
   Upstream Beads' `ISSUE_CREATION.md` makes the same design-versus-acceptance distinction.
4. `## Wanted / Now`.
   State what is wanted now.
   State what holds now.
5. `## Acceptance Criteria` (required).
   Use `- [ ]` for each criterion.
   Make each criterion something that can be seen or measured.
   Write the failing test first.
   Keep acceptance stable when the design changes.
6. `## Success Criteria` (epics only).
   State how a reader can tell the epic is done.
7. `## Decided`.
   Name who decided and the date.
8. `## Not part of this`.
   List excluded work with item ids.
9. `## Where`.
   Link permanent, commit-pinned locations only.
10. `## Related`.
    Link related items by id.

## 4. Title rule

- Start the title with a verb.
- Name the thing after the verb.
- Keep the title at most 45 characters.
- Count the characters before creating the item.

## 5. Style

- Write one sentence with one idea.
- Follow `standards/writing.md`.
- Do not use an STE approved-vocabulary dictionary for item text.

## 6. Human-only work

- File a blocking `needs-human` item when a person must decide first.
- Make the work item depend on the `needs-human` item.
- File a `by-hand` collector item when a person must try something by hand.
- List each hand step in the collector's body.
- Never mark human-only work `ready` for an agent run.
- A person marks an item `ready`.

## 7. Links

- Set `parent` for child items.
- Set `depends_on` for blockers.
- Add the `depends_on` link whenever the text says "waits for".
- Add the `depends_on` link whenever the text says "blocked by" or "needs first".
- Link `Related` items by id, not by title alone.

## 8. Create and check

- Create interactively through `scripts/beads.sh` only.
- Never call the underlying tracker command directly.
- Pass the body on standard input: `scripts/beads.sh create "TITLE" --body-file - < body.md`.
- Set `type`, `labels`, `parent` and `depends_on` with the flags that `scripts/beads.sh create --help` shows.
- Do not split sections into native flags interactively.
- The factory adapter does the section split on the factory path.
- Do not promise `priority` on the factory path.
- The factory path has no priority field.
- Run `scripts/beads.sh lint <id>` on the new item.
- Run `scripts/beads.sh dep cycles`.
- Fix both before showing the item to the requester.
- Apply the stranger test before showing the item.
  Could I start now?
  Which word do I not know?
  Whom would I ask?
- Fix any answer that is no, a word or a person by writing it into the item.
