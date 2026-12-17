---
name: experiment-retro-factory
description: Use when looking back at the finished cells of a loop experiment (a comparison of setups of the factory's task loop) to say what to change in the factory itself (its harness, loop, graph, prompts and parameters). Writes went_well, went_wrong and suggestions with evidence, and names the variant that would test each suggestion.
---

# Retro of an experiment, for the factory

You judge the factory's environment, not the model that ran in it and not the experiment's method. Read the report
first, then the cells that stand out (the slowest, the ones with the most attempts or harness repairs, a cell that did
not pass), then their ledgers and transcripts.

## Rules

- The arms have blind labels (`A`, `B`, `C`, and `baseline`). You do not know the model behind a label and do not need to.
- A suggestion drawn from a result the report marks `screening:` or inconclusive is a hypothesis to test, not a finding:
  say so.
- Where a parameter of the lab graph can express a suggestion (`attempts`, `reviewers`, the loop, a prompt), name the
  variant that would test it, so the next experiment can start from it.
- An entry with no evidence is a guess: leave it out. Say what you can show; a thin experiment has short lists.

## Answer

Write `retro.json` with three lists, `went_well`, `went_wrong` and `suggestions`. Each entry has:

- `category`: `navigation`, `automated-checks`, `coding-standards`, `agents-md`, `tool-economy`, `information-access` or `other`;
- `severity`: `high`, `medium` or `low`, by how much it cost the cells or would cost the next ones;
- `text`: what happened, and for a suggestion the change and its test variant;
- `block`: the part targeted: a node id, a prompt, a check, a gate, `harness` or `params`;
- `evidence`: at least one pointer, each `task:ID`, `finding:ID`, `ledger:SEQ`, `transcript:NAME` or `record:PATH`.

If the work cannot be done, write `{"blocked": {"reason": "..."}}` instead.
