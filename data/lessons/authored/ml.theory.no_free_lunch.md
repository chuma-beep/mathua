# The no free lunch theorem

The no free lunch theorem says that averaged over all possible objectives, every optimisation algorithm performs the same. Any advantage on one problem is paid for on another.

## The averaging

Uniformly average over all functions from a finite domain to a finite range. Every algorithm has the same expected performance.

## The count

With \(n\) binary inputs there are \(2^n\) objectives. The symmetry of the average is what forces the result.

## The escape

Real problems are not uniform over all objectives. A prior or an inductive bias is what makes learning possible.

To check your understanding, average over functions, count the objectives and name the prior.

No free lunch is a statement about averages, not about every problem.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (no learner dominates over all target functions)

For any learner and any finite domain, there exists a target function on which its expected error is at least that of random guessing; averaged over all targets with uniform prior, every learner has the same expected off-training error.

## Proof

The argument averages the error over all $2^n$ target functions on $n$ points. For a fixed learner and a fixed test point, exactly half the targets disagree with the learner's prediction, because the targets are equidistributed over all labellings. Hence the average error is $1/2$ for every learner, so no learner can beat the average and for every learner there is a target at least as bad as chance.

## Worked example

**Step 1.** Domain of 2 points, learner predicts the majority of the training labels.
**Step 2.** Averaged over the four possible targets, the error on a held-out point is $1/2$.
**Step 3.** A learner that always predicts 1 also averages $1/2$.

**Answer.** both learners average $1/2$ over all targets.

**Check.** The average is the same, but on any particular target the two differ, which is why prior knowledge about the task is what makes learning possible.

### Common mistake

concluding that learning is impossible; the theorem is about the uniform average over all targets, not about any real task with structure.
