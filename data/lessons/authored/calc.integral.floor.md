# Integrals of floor functions

The integral of a floor function is a sum of constant pieces. Each integer interval contributes its floor value times its length.

## Staircase integrals

Between consecutive integers the floor is constant. The integral over an interval is the sum of the values times the subinterval lengths. The result is exact.

## Counting jumps

The number of jumps across an interval is the number of integers strictly inside it. Each jump changes the floor by one. The total integral can be computed by counting the steps.

## The exact sum

For a floor from zero to n, the integral equals the sum of the integers from zero to n minus one. The formula is n times n minus one divided by two. No approximation is needed.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Integrating the floor function)

On each interval \([k,k+1)\) with integer \(k\), \(\lfloor t\rfloor = k\). Hence for integers \(m<n\),
\[
\int_m^n \lfloor t\rfloor\,dt = \sum_{k=m}^{n-1} k = \frac{(n-1)n}{2} - \frac{(m-1)m}{2}.
\]
In particular \(\int_0^n \lfloor t\rfloor\,dt = n(n-1)/2\).

## Proof

Split \([m,n]\) at the integers. On \([k,k+1]\) the function equals \(k\) except at the single endpoint \(k+1\), and changing a function at finitely many points does not change its integral. The integral of the constant \(k\) over a unit interval is \(k\), so the pieces sum as stated.

## Worked example

Compute \(\int_0^3 \lfloor t\rfloor\,dt\). The breakpoints are \(0,1,2,3\). On \([0,1)\) the value is \(0\), on \([1,2)\) it is \(1\) and on \([2,3)\) it is \(2\). The integral is \(0+1+2=3\).

**Answer.** \(3\).

**Check.** The formula gives \(3\cdot2/2=3\). The graph is three unit-width steps of heights \(0,1,2\).

### Common mistake

The floor function is not continuous, but that does not prevent it from being integrable: it has only jump discontinuities at integers. A common error is to keep the value \(3\) on the last interval; \(\lfloor t\rfloor = 2\) on \([2,3)\). For a negative interval, \(\int_{-1}^{0}\lfloor t\rfloor\,dt = -1\), because the value there is \(-1\).
