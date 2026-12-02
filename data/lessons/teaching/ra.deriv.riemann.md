# The Riemann Integral

**Riemann integral:** the limit of sums of the form value times subinterval length as the partition is refined, defined when the upper and lower sums meet at a single number.

## Partitions and sums

A partition cuts an interval into finitely many subintervals. On each subinterval a sample point is chosen and the function value there is multiplied by the length of the subinterval; the sum of those products is a Riemann sum. The integral is the limit of these sums as the partition is refined and the longest subinterval shrinks to zero, provided the same limit is reached no matter how the sample points are chosen. The condition is about the whole family of sums, not a single sequence of them.

## Upper and lower sums

The upper sum uses the supremum of the function on each subinterval and the lower sum uses its infimum, so the lower sum never exceeds the upper sum for the same partition. Refining a partition raises the lower sums and lowers the upper sums, so both sequences become tighter. The function is Riemann integrable exactly when the upper and lower sums can be brought arbitrarily close, which happens exactly when the set of discontinuities has measure zero. Continuous functions and monotone functions both pass this test.

## Worked: a right-endpoint sum

For the function that reports its input, the right-endpoint sum over equal subintervals sums the sample values times the common length. The arithmetic collapses to the square of the interval length times the triangular sum of the first n integers divided by n, which reduces to the interval length squared times n plus one over two n. As n grows this tends to half the square of the interval length, which is the integral, and the error is exactly the interval length squared over two n.

## Theorem (Riemann's criterion)

A bounded $f : [a,b] \to \mathbb{R}$ is Riemann integrable if and only if for every $\varepsilon > 0$ there is a partition $P$ with $U(f,P) - L(f,P) < \varepsilon$. Equivalently, $f$ is integrable iff its set of discontinuities has measure zero.

## Proof

If such partitions exist for every $\varepsilon$, the lower and upper integrals are squeezed together and $f$ is integrable. Conversely, integrability gives partitions with upper sum below $\int f + \varepsilon/2$ and lower sum above $\int f - \varepsilon/2$, whose difference is below $\varepsilon$. The measure-zero characterisation follows by showing that a bounded function with a discontinuity set of positive measure has some oscillation $\eta > 0$ on a set of positive measure, which forces every fine partition to have $U - L \ge \eta\cdot m(E) > 0$.

## Worked example

Check integrability of $f(x) = 1$ on the rationals and $0$ elsewhere on $[0,1]$.

**Step 1.** On every subinterval the supremum is $1$ and the infimum is $0$.

**Step 2.** For any partition $U = 1$ and $L = 0$.

**Step 3.** $U - L = 1$ for every partition, so the criterion fails.

**Answer.** The Dirichlet function is not Riemann integrable.

**Check.** The discontinuity set is all of $[0,1]$, of measure $1$, so the measure-zero characterisation agrees.

### Counterexample

Integrability can survive infinitely many discontinuities. Thomae's function, equal to $1/q$ at $p/q$ in lowest terms and $0$ irrational, is discontinuous exactly at the rationals, a countable set of measure zero, so it is Riemann integrable with integral $0$. Countably many jumps are harmless; a set of positive measure of discontinuities is not.
