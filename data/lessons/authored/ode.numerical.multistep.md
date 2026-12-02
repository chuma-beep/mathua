# Multistep methods

A multistep method uses several previous solution values to advance one step. Adams-Bashforth methods are explicit and Adams-Moulton methods are implicit.

## Apply the multistep formula

The two-step Adams-Bashforth update is y next equals y plus h times three halves f sub n minus one half f sub n minus 1. The previous slope is stored from the last step. The formula is a weighted average of recent slopes.

## Determine the order

The order is the power of h in the leading local error term. Adams-Bashforth with k steps has order k. A higher order needs more history but gives a smaller error.

## Check zero stability

The roots of the first characteristic polynomial must lie inside or on the unit circle. A root outside the circle makes the method unstable. A double root on the circle also fails the strict stability test.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Adams-Bashforth two-step and zero-stability)

The two-step Adams-Bashforth formula
$$y_{n+1}=y_n+\frac h2\bigl(3f_n-f_{n-1}\bigr)$$
has order 2 and its stability region is the lens-shaped set where $|\,1+\tfrac32 z-\tfrac12 z^2\,|\le1$ on the test equation; a linear multistep method converges iff it is consistent and zero-stable, that is, all roots of its first characteristic polynomial lie on or inside the unit circle and roots on the circle are simple.

## Proof

Integrating the interpolating polynomial through $(t_{n-1},f_{n-1})$ and $(t_n,f_n)$ over $[t_n,t_{n+1}]$ gives the weights $\tfrac32,-\tfrac12$ and a remainder of order $h^3\ddot f$, hence order 2. The convergence statement is the Dahlquist equivalence theorem: consistency gives the local error, zero-stability prevents error amplification, and their combination yields convergence; for this method the characteristic polynomial is $\rho(\zeta)=\zeta^2-\zeta$, with roots $0$ and $1$, the latter simple, so it is zero-stable.

## Worked example

$y'=-2y$, $h=0.1$, exact start $y_1=0.81873$, one further step.

**Step 1.** $f_1=-1.63746$, $f_0=-2$.

**Step 2.** $y_2=0.81873+0.05(3(-1.63746)-(-2))=0.81873+0.05(-2.91238)=0.67311$.

**Step 3.** The exact $e^{-0.4}=0.67032$, so the error is $0.0028$, comparable to Heun's.

**Answer.** $y_2=0.67311$.

**Check.** The one-step method needs a starting value; here it came from the exact solution, which is the standard device in error analysis.

### Common mistake

Using a multistep method without a proper startup scheme. The first values must come from a one-step method of at least the same order, otherwise the global order collapses to that of the starter.
