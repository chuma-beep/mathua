# Stability of an Algorithm

**Backward stability:** an algorithm is backward stable when the answer it returns is the exact answer to a nearby problem whose data differ from the given data by a small relative amount.

## Pushing the error back into the data

Instead of asking how far the computed answer is from the true one, backward stability asks which nearby problem the answer solves exactly. If that problem is within a tiny relative perturbation of the original, the algorithm did the best a finite-precision method can do. The distance between the answer and the truth is then governed by the condition number.

## Worked: an accumulation of roundoff

Summing numbers in a different order gives slightly different answers, but each computed partial sum is the exact sum of a slightly perturbed list of the same numbers. The algorithm is backward stable; the variation between orders reflects the condition of the summation, which is mild when the terms have one sign and worse when they cancel.

## Why it is the right standard

Backward stability separates the part of the error an algorithm controls from the part the problem imposes. A backward-stable method on a well-conditioned problem has a relative error near machine epsilon, which is the best possible. On an ill-conditioned problem even a backward-stable method is inaccurate, and the blame lies with the problem.

## Theorem (forward and backward stability)

An algorithm is backward stable if its result is the exact answer to a slightly perturbed problem, with perturbation of order $u$ times the data; it is forward stable if the forward error is of order $\kappa u$. Backward stability plus a well-conditioned problem implies an accurate answer.

## Proof

Backward stability bounds the distance from the computed to the exact solution by the condition number times the size of the equivalent perturbation, by definition of the condition number as the worst-case amplification. Hence a backward stable algorithm on a problem with $\kappa$ of order one gives a forward error of order $u$.

## Worked example

Solve $x^2-2x+1=0$ by the school formula versus a stable variant.
**Step 1.** The roots are both 1; the formula gives $(2\pm0)/2=1$ exactly, so this case is benign.
**Step 2.** For $x^2-10^{8}x+1=0$ the formula gives roots $10^{8}$ and $10^{-8}$ by cancellation of nearly equal numbers.
**Step 3.** The stable variant computes the large root by the formula and the small root as $c/(a\cdot\text{large})$, giving $10^{-8}$ to full precision.

**Answer.** the naive formula is backward stable for the large root and forward unstable for the small one; the product form fixes it.

**Check.** $10^{8}\cdot10^{-8}=1=c/a$, so the two roots multiply to the constant term as Vieta requires.

### Common mistake

Calling an algorithm unstable because one root is inaccurate; stability is a statement about the whole computation, and the perturbation here is in the problem, not the formula.
