# First-order methods at scale

A first-order method uses only gradients, so each iteration costs linear time and constant memory beyond the variables.

## Cheap iterations

One gradient costs about as much as one matrix-vector product. No factorisation is formed, so the cost per step stays linear in the problem size.

## Memory

Beyond the variables and one or two vectors the method needs little storage. That is what lets it run on models too large to factorise.

## Convergence

The iteration count grows with the condition number. A well-conditioned problem converges quickly and a badly conditioned one needs acceleration or preconditioning.

To check your understanding, cost one gradient, count vectors and read the condition number.

First-order methods trade iteration count for iteration cost.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compare a first-order and a second-order step at \(m=10^6\) variables.

**Step 1. Gradient cost.** One gradient costs about \(m\) operations when the problem is sparse, so roughly \(10^6\).

**Step 2. Newton cost.** Forming and factorising a dense Hessian costs about \(m^3=10^{18}\), which is out of reach.

**Step 3. Compare iteration counts.** The first-order method may need thousands of iterations but each is cheap; Newton needs tens but each is impossible.

**Answer.** At this size only the first-order route is available, and the conditioning decides how many iterations it takes.

**Check.** With a condition number of \(10^4\), first-order convergence needs about \(10^4\) iterations for full accuracy, which is still far cheaper than one Newton factorisation.

## Theorem

First-order methods have per-iteration cost \(O(m)\) and iteration count proportional to the condition number. Second-order methods have iteration count nearly independent of conditioning but per-iteration cost at least \(O(m^2)\), which is why they dominate only at moderate size or with structure.

### Common mistake

Judging a method by its iteration count alone. Total work is iterations times cost per iteration, and the comparison reverses at large size.
