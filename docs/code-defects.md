# Code defects found by a documentation audit

This file records three defects that a documentation sweep found in code. All
three are now resolved. It is kept as history, not as an open defect list.

## 1. Daily XP goal fallback literal

**Original location:** `internal/scoring/updater.go:73`

The updater used `dailyGoal := 10` when a learner had no stored goal, while
`xp.DefaultDailyGoal` is 30. A learner with no stored goal was measured against
10 XP/day.

**Resolved.** The fallback is now `xp.DefaultDailyGoal`, and
`internal/scoring/scoring_test.go` asserts that a learner with no stored goal
falls back to the package constant.

## 2. `-repair-grading` fallback threshold

**Original location:** `internal/repair/repair.go`

The repair replay used `required_streak = 3` and `AvgTimeSeconds = 10` when the
concept was absent from the DAG or its stored threshold was zero. The replay
could therefore differ from the live engine.

**Resolved 2026-10-23.** The replay doc comment names the fallback, and
`TestRepair_ReplayFallbackWhenConceptAbsentOrZeroThreshold` pins it. The same
pass aligned the replay with the live engine: the streak reset happens before
grading, and the review clock comes from the attempt that met the threshold.

## 3. `complex.adv.polar` rounded argument

**Original location:** `internal/generator/complex/generators.go`, `polarGen`.

The generator rounded `arctan(b/a)` to a whole degree, so `(3, 4)` produced
`5(cos 53° + i sin 53°)`. The grader accepted integers only, so a learner who
typed the accurate `53.13°` could be marked wrong.

**Resolved.** `polarGen` now uses only axis angles 0, 90, 180 and 270, where the
sine and cosine are exact. `TestPolarGenExactAngles` enforces exact answers. The
old 53.13-degree case is no longer generated.

## What this document is not

It is not an open defect list and not a claim that the rest of the product has
no defects. New correctness defects belong in the current audit record, not in
this historical file.
