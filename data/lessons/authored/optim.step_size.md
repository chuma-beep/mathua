# Step size and convergence

The step size controls how far gradient descent moves. Too small and progress is slow, too large and the iterates oscillate or diverge. For a quadratic there is an exact interval of stable sizes, and a natural choice inside it, which makes the trade-off quantitative rather than a matter of taste.

## Testing a step size

On a quadratic with curvature, the iteration is stable exactly when the step size is below twice the reciprocal of the largest curvature. The fastest convergence for a simple quadratic uses the reciprocal of the curvature, and for a general quadratic the reciprocal of the largest eigenvalue. Testing a proposed size means comparing it with that bound.

## Counting iterations

For a quadratic, the error contracts by a fixed factor per step, so the number of steps needed to reach a tolerance follows from a logarithm. If the contraction factor is r, the iteration count is the logarithm of the tolerance ratio divided by the logarithm of r. Counting this way shows why a badly conditioned problem is slow even with a perfectly chosen size.

## Choosing a stable step

A stable step for an unknown curvature can be obtained by a line search, which reduces the size until decrease is observed. A fixed step is safe only when a bound on the curvature is known. The two strategies differ in what they assume, and a method that reports divergence usually had neither a bound nor a search.

The step size is where stability lives. Understanding the quadratic case gives the reference against which backtracking and exact line searches can be read.

## Worked example

Compare step sizes \(0.4\) and \(1.1\) on \(f(x)=x^2\) from \(x_0=1\).

**Step 1. Write the iteration.** \(x_{k+1}=x_k-2\eta x_k=(1-2\eta)x_k\).

**Step 2. Substitute \(0.4\).** The factor is \(0.2\), so \(x_k=0.2^k\), and the iterates \(1,0.2,0.04,\dots\) converge.

**Step 3. Substitute \(1.1\).** The factor is \(-1.2\), so \(x_k=(-1.2)^k\), and the iterates \(1,-1.2,1.44,\dots\) grow and alternate in sign.

**Answer.** \(0.4\) converges, \(1.1\) diverges.

**Check.** The boundary is \(\eta=1/L=1\), where the factor is \(-1\) and the iterates oscillate forever without shrinking.

## Theorem

For a quadratic with largest curvature \(L\), gradient descent with fixed step converges exactly when \(0<\eta<2/L\), and the error shrinks by the factor \(\max|1-\eta\lambda_i|\) per step. The best fixed step is \(2/(L+\mu)\) with \(\mu\) the smallest curvature.

### Common mistake

Reading divergence as a bug in the formula. With \(\eta>2/L\) the method is doing exactly what it says and the step is simply too large for the curvature.
