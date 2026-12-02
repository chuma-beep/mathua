# Integrals of piecewise functions

A definite integral over a piecewise function is the sum of the integrals over the pieces.

## Splitting at the break

Locate the point where the formula changes. Split the integral at that point.

Use the branch that is active on each subinterval. Do not apply one formula across the break.

The break belongs to exactly one branch, so the split is clean.

## Constant pieces

On a constant piece, the integral is the value times the length of the interval.

For \(f(x)=a\) on \([0,c]\), the contribution is \(ac\). For \(f(x)=b\) on \([c,d]\), it is \(b(d-c)\).

Constant pieces are rectangles, so no antiderivative is needed.

## Adding the contributions

Add the pieces. The total is independent of the order in which the pieces are integrated.

Check that the intervals meet at the break and do not overlap. A gap or overlap changes the total.

A quick sketch of the two rectangles checks the arithmetic.

For example, \(f(x)=2\) on \([0,3]\) and \(f(x)=5\) on \([3,7]\) integrates to \(2·3+5·4=26\).

## Theorem (Integrating a piecewise function)

Let \(f\) be integrable on \([a,b]\) and let \(a=c_0<c_1<\cdots<c_n=b\). Then
\[
\int_a^b f(x)\,dx = \sum_{k=1}^{n} \int_{c_{k-1}}^{c_k} f(x)\,dx .
\]
If \(f\) is given by a different formula on each subinterval, each integral is evaluated with its own formula, and the values at the breakpoints do not affect the result.

## Proof

For a partition that refines the breakpoints, every Riemann sum over \([a,b]\) splits into the sum of the Riemann sums over the subintervals \([c_{k-1},c_k]\). Taking the mesh to zero, each sub-sum converges to the corresponding integral, and a finite sum of convergent terms converges to the sum of the limits. That proves additivity. Changing \(f\) at finitely many points changes no Riemann sum in the limit, because the affected rectangles have total width tending to zero, so breakpoint values are irrelevant to the value of the integral.

### Common mistake

The common error is to apply a single formula across a breakpoint. For \(f(x)=x\) on \([0,1]\) and \(f(x)=2-x\) on \([1,2]\), integrating \(x\) on the whole interval gives 2 instead of the correct \(1/2+1/2=1\). A second error is to include the breakpoint twice with two different formulas; the point has measure zero, so either choice is harmless, but the two one-sided pieces must each be integrated on its own closed subinterval.
