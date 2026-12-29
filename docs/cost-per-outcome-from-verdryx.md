# Cost per outcome: counted by runs, as TokenFuse and verdryx count it

An agent sets an outcome on a call (`x_outcome`). What succeeds or fails is the run. From v0.13.0 CostCrew counts runs;
until v0.12 it counted tagged calls, and an agent that tagged each step of a case made its figure cheaper without doing
more work.

## The figure

```
lower = money of every run that ended with an outcome / runs that succeeded
upper = all of the month's AI spend                   / runs that succeeded
```

- A run that failed is in both: the attempts that failed are part of what a success cost.
- A run succeeded when its last outcome is one of `success_outcomes`, a setting of the TokenFuse FOCUS export connector.
  Empty means `case_resolved`.
- The two are one figure once every run has an outcome.
- A run with no outcome that did in fact succeed would lower both. The range shows how much money is unexplained; it is
  not an interval the true figure must lie in.
- With no successful run there is no figure, and the reason is printed in its place.
- An amount the gateway priced at its fallback rate is an estimate and is in neither. Its run is still a run, so the figure is
  too low by it, and every page that shows the figure names the amount. A month of nothing but estimates has no figure.

On TokenFuse's published trace (`internal/finops/testdata/parity`) five runs succeeded, two did not and one set no outcome:
6.432249 / 5 = 1.29 and 6.527752 / 5 = 1.31, where the rule before gave 0.73.

## The last outcome of a run

| rows | which one is last |
|---|---|
| one gateway door, with `x_step` | the highest step; the time when one step is written twice |
| rows from an export before 1.38, no `x_step` | the latest time |
| two doors, or rows with and without a step in one run | the last outcome of each, then the latest time |
| two different outcomes at one instant | neither: the run is `(ambiguous)` |

## Beside TokenFuse and verdryx

The table on /ai/runs has the rows of `tokenfuse outcomes`: runs, calls, refused calls and cost for each outcome, a refused
call counted as a call and never as money. Four differences are deliberate:

- a month is a month: a run that crosses its end is in both months, with each one's part;
- a call priced at the gateway's fallback rate is an estimate, shown apart and left out of the cost, because CostCrew's costs
  are held against bills. TokenFuse and verdryx add it to theirs, so on a month with such calls the three figures differ: four
  successful runs, one of 1.00 by the price list and three of 5.00 by the fallback rate, are 4.00 a run there and 0.25 here,
  with 15.00 named as left out;
- two different outcomes at one instant are `(ambiguous)` when no step orders them;
- a run seen at two gateway doors is one run here. TokenFuse reads one door's trace at a time, so there it is one run in each.

## What it is not

An outcome is what the agent says happened. A business outcome feed, where one is connected, is counted instead of it, and
the KPI's note says which of the two it is.

The rules, with their edges and tests, are [invariant 121](invariants/121.md).
