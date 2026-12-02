# Perturbation methods

Perturbation methods expand a solution in a small parameter. The leading term solves a simpler problem and later terms correct it.

## Find the leading term

Set the small parameter to zero and solve the reduced problem. This gives the zeroth-order approximation. It is the base around which the correction is built.

## Compute the first correction

Substitute the expansion into the equation and collect the first power of the parameter. Solve the resulting linear problem for the first correction. The correction is often a polynomial or a simple exponential.

## Check the validity range

The expansion is useful only while the correction is smaller than the leading term. A secular term that grows without bound signals a breakdown. Rescaling the variable can extend the range.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (regular perturbation and the secular-term failure)

For $y'+y=\varepsilon y^2$ with $y(0)=1$, the regular expansion $y=y_0+\varepsilon y_1+\cdots$ solves a triangular hierarchy of linear problems and gives $y=1+\varepsilon(e^{-t}-e^{-2t})+O(\varepsilon^2)$, valid for $t\ll1/\varepsilon$; the term growing like $e^{-t}$ against the base solution produces an error that is $O(\varepsilon e^{t})$ relative, so the expansion fails on long times.

## Proof

Collect powers of $\varepsilon$. At order zero, $y_0'+y_0=0$, $y_0(0)=1$. At order one, $y_1'+y_1=y_0^2=e^{-2t}$, $y_1(0)=0$, whose solution is $e^{-t}-e^{-2t}$. Each order is a linear equation with continuous forcing, so the coefficients exist and are unique.

## Worked example

Same problem with $\varepsilon=0.1$.

**Step 1.** $y_0=e^{-t}$, $y_1=e^{-t}-e^{-2t}$.

**Step 2.** At $t=1$: $y_0=0.3679$, $y_1=0.2325$, so $y\approx0.3912$.

**Answer.** $y\approx e^{-t}+0.1(e^{-t}-e^{-2t})$ for moderate $t$.

**Check.** The expansion of the exact solution $y=1/(e^{t}-... )$ agrees to first order when $0.1\ll1$.

### Common mistake

Using the regular expansion on a long interval. When the correction grows like $t e^{-t}$ or the frequency shifts, one needs multiple scales or averaging; pretending the series is uniform in $t$ gives wrong asymptotics.
