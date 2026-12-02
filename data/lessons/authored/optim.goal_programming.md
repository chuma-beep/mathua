# Goal programming

Goal programming measures how far a solution falls from targets and minimises those deviations. It is a multiobjective method built from preferences.

## Goals and deviations

Each objective has a target and two deviation variables, one for falling short and one for overshooting. The objective is a weighted sum of the deviations.

## Weighted deviations

The weights encode the relative cost of missing each target. A weight of zero turns the target into a constraint that may be missed for free.

## Lexicographic order

A lexicographic version minimises the largest deviation first, then the next, which prevents a large miss from being hidden by many small wins.

To check your understanding, write a deviation, apply weights and rank deviations.

Goal programming is the language of targets, and the weights are the policy.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

With targets cost \(\le100\) and risk \(\le5\), minimise \(3d_1^+ + d_2^+\) where \(d^+\) is the overshoot.

**Step 1. Write the deviations.** Cost \(=100-d_1^++d_1^-\) and risk \(=5-d_2^++d_2^-\), all deviations nonnegative.

**Step 2. Score a candidate.** A design with cost \(120\) and risk \(6\) has \(d_1^+=20\) and \(d_2^+=1\), scoring \(61\).

**Step 3. Compare.** A design with cost \(95\) and risk \(7\) scores \(0+2=2\), so the second is preferred despite missing the risk target more in absolute terms.

**Answer.** The weights decide, and here the cost overshoot is penalised three times as heavily.

**Check.** Setting the cost weight to \(0.5\) would reverse the choice, which shows that the weights carry the decision.

## Theorem

Weighted goal programming is a weighted-sum method on the deviation variables, so it returns supported points of the deviation front. Lexicographic goal programming orders the goals instead and avoids trading a high-priority goal for a low one.

### Common mistake

Treating the weights as objective weights. They weight deviations from targets, and a goal that is already met contributes nothing further.
