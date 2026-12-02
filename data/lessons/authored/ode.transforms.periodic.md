# Laplace transforms of periodic functions

A periodic function has a Laplace transform determined by one period. The transform is a geometric series of shifted copies.

## Compute a periodic transform

Integrate the function over one period and divide by one minus the exponential of minus s times the period. The numerator is the transform of the first period. The denominator sums the repeated periods.

## Identify the period

The period is the smallest positive T with f of t plus T equal to f of t. Read it from the graph or the formula. The transform formula uses that T, not the frequency alone.

## Invert the periodic response

The inverse transform is a sum of shifted copies of the single-period response. The geometric series can be inverted term by term. The result is periodic with the same period.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (transform of a periodic function)

If $f$ has period $T$ and is piecewise continuous, then
$$F(s)=\frac{1}{1-e^{-sT}}\int_0^{T}e^{-st}f(t)\,dt.$$

## Proof

Split $\int_0^\infty$ into intervals $[kT,(k+1)T]$. On the $k$-th interval substitute $t=kT+\tau$ and use $f(kT+\tau)=f(\tau)$: the integral becomes $e^{-ksT}\int_0^{T}e^{-s\tau}f(\tau)\,d\tau$, and summing the geometric series $\sum_k e^{-ksT}=1/(1-e^{-sT})$ gives the formula.

## Worked example

Take the square wave equal to $1$ on $[0,1)$ and $0$ on $[1,2)$, period $T=2$.

**Step 1.** $\int_0^2e^{-st}f\,dt=\int_0^1e^{-st}dt=\frac{1-e^{-s}}{s}$.

**Step 2.** Divide by $1-e^{-2s}$.

**Answer.** $F(s)=\dfrac{1-e^{-s}}{s(1-e^{-2s})}$.

**Check.** Since $1-e^{-2s}=(1-e^{-s})(1+e^{-s})$, this equals $\frac{1}{s(1+e^{-s})}$, the known geometric form $\frac1s\sum_{k\ge0}(-1)^ke^{-ks}$.

### Common mistake

Using only the first period. The factor $1/(1-e^{-sT})$ is the geometric repetition; omitting it leaves the transform of the truncated one-period pulse.
