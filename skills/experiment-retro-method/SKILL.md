---
name: experiment-retro-method
description: Use when reviewing the method of a finished loop experiment (a comparison of a model, quant, context or loop setup on one frozen task) from its report and its computed diagnostics, to say whether it could be trusted and how the next one becomes fairer. Writes proposals, each citing a diagnostic.
---

# Retro of an experiment's method

You judge the experiment's method, not the factory and not the models. Read the report and the computed diagnostics, say
whether the numbers can bear the conclusion the report draws, and propose what the next experiment should change.

## Rules

- The arms have blind labels (`A`, `B`, `C`, and `baseline`). Do not try to find out which model is behind a label.
- A proposal applies to the next experiment. Never rescore a finished one.
- The diagnostics are numbers the tool computed: `noise_floor`, `power`, `gate_saturation`, `clear_share`,
  `order_effects`, `weight_dominance`, `judge_overlap`, `confounding`, `tooling_health`. Interpret them; do not recompute
  them and do not invent others. A diagnostic with `available: false` says why: that is itself a proposal (more baseline
  cells, a full run instead of a fast one).
- Every proposal cites exactly one diagnostic. A proposal that rests on none is an opinion: leave it out.

## Categories

`noise` (the baseline's spread against the differences claimed), `power` (could N repeats tell the difference that
matters), `gate` (a gate that passed or failed in every cell told nothing), `confounds` (an arm differs from the baseline
in more than one layer: propose splitting it), `task-coverage` (one frozen task may not stand for the loop), `weights`
(one KPI decided the score, or the ranking changes with the weights), `judge-bias` (the judge is a candidate), `tooling`
(refused or invalid cells, reruns, tool errors).

## Answer

Write `experiment-retro.json`: `{"proposals": [{"category", "severity", "text", "diagnostic"}]}`. `category` is one of the
eight above, `severity` is `high`, `medium` or `low` by how much it undermines the result, `diagnostic` is one of the nine
names, `text` says what to change and what would test that the change helped. At least one proposal; an experiment that was
fine gets one low-severity proposal that says so and cites the diagnostic that shows it. If the work cannot be done, write
`{"blocked": {"reason": "..."}}` instead.
