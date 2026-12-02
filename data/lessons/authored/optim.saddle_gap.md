# The saddle-point gap

The saddle gap measures how far a pair is from equilibrium. It is the worst improvement either player could make by moving alone, so a small gap certifies that the pair is nearly optimal.

## The definition

The gap is the maximum over the second block of the value minus the minimum over the first block, evaluated at the candidate pair. Both terms are single-block optimisations, so the gap can often be bounded without solving the full problem.

## Certification

A gap below a tolerance proves that the candidate pair is within that tolerance of the equilibrium value, for any function, convex or not. That makes the gap a stopping rule that does not assume the method converges.

## Computing the gap

For a bilinear problem the two single-block maxima are linear programs, so the gap is computable exactly. For a general convex-concave function the two terms need a small inner solve, and that cost is the price of a certificate.

To check your understanding, maximise over the second block, bound the distance to equilibrium and solve two single-block problems.

The saddle gap turns a convergence claim into a number, and a number can be checked.

## Worked example

For \(L(x,y) = xy\) on \([-1,1]^2\), at the point \((x,y) = (1,1)\), compute the saddle-point gap.

**Step 1.** The gap is \(\sup_{y'} L(x,y') - \inf_{x'} L(x',y)\).

**Step 2.** With \(x = 1\), \(\sup_{y'} y' = 1\). With \(y = 1\), \(\inf_{x'} x' = -1\).

**Step 3.** The gap is \(1 - (-1) = 2\).

**Step 4.** At the saddle point \((0,0)\), both terms are \(0\), so the gap is \(0\).

**Answer.** Gap \(2\) at \((1,1)\), gap \(0\) at the saddle point.

**Check.** The gap is non-negative everywhere, because \(\inf_{x'} L(x',y) \le L(x,y) \le \sup_{y'} L(x,y')\), and it vanishes exactly when \(x\) minimises \(L(\cdot,y)\) and \(y\) maximises \(L(x,\cdot)\).

## Derivation

For a convex-concave \(L\), the gap
\[
\epsilon(x,y) = \sup_{y' \in \mathcal{Y}} L(x,y') - \inf_{x' \in \mathcal{X}} L(x',y)
\]
bounds the distance to optimality in value: if \((x^\star,y^\star)\) is a saddle point with value \(L^\star\), then \(L(x,y^\star) - L(x^\star,y) \le \epsilon(x,y)\) and \(0 \le f(x) - f^\star \le \epsilon\), \(0 \le f^\star - g(y) \le \epsilon\) for the induced primal and dual values. So a small gap certifies a small duality gap, and a gap that does not shrink rules out convergence. In practice the two suprema are estimated by running the best response or by sampling.

### Common mistake

Reporting the gap of the averaged iterates as if it were the gap of the current ones. Averaging improves the gap bound, but the pair actually returned may have a much larger gap; the certificate must be computed for the point the user will use.
