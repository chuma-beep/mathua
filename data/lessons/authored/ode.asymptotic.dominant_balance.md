# Dominant balance

Dominant balance chooses the scaling of a boundary layer or a singular solution by requiring at least two terms of the equation to be the same size. The exponents come from a small algebraic system rather than from guessing.

## The scaling ansatz

The independent and dependent variables are scaled by powers of the parameter. Substituting the ansatz multiplies each term by a different power, and the powers are read off from the exponents.

## Balancing exponents

Setting the exponents of two terms equal gives a linear equation for the scaling exponents. A second balance may be needed when three terms compete, and the consistent solution is the one that leaves no term larger.

## Consistency

After the exponents are chosen, every remaining term must be no larger than the balanced pair. A term that is larger means the balance was wrong and another pair must be selected.

To check your understanding, scale both variables, equate two exponents and compare the remaining terms.

Dominant balance is the general method behind boundary-layer and singular-solution scaling, and it is entirely algebra.

## Theorem (dominant balance finds the layer width)

For $\varepsilon y''+xy'+y=0$ near $x=0$, the two-term balance $\varepsilon y''\sim xy'$ requires $x\sim\sqrt\varepsilon$, so the layer width is $\sqrt\varepsilon$, not $\varepsilon$. In general, balancing two terms with powers $x^{p}\varepsilon^{q}$ gives the distinguished limit.

## Proof

Look for a scaling $x=\delta X$ with $y$ analytic in $X$. Then $y'\sim\delta^{-1}$ and $y''\sim\delta^{-2}$, so the three terms scale as $\varepsilon\delta^{-2}$, $\delta X\cdot\delta^{-1}=X$, and $1$. The term $\varepsilon y''$ can balance $xy'$ only if $\varepsilon\delta^{-2}\sim1$, that is $\delta\sim\sqrt\varepsilon$; with that choice the coefficient term $y$ is smaller, so the balance is consistent and gives $y_{XX}+\tfrac{X}{2}y_X+\cdots=0$.

## Worked example

Take $\varepsilon=0.01$, so $\delta=0.1$.

**Step 1.** The inner equation is $y_{XX}+\frac{X}{2}y_X=0$.

**Step 2.** Then $y_X=Ce^{-X^2/4}$, so $y=A+B\int_0^Xe^{-s^2/4}ds$, bounded as $X\to\infty$ only if $B$ is chosen so the profile saturates.

**Step 3.** The transition happens over $X$ of order one, that is $x$ of order $0.1$, not $0.01$.

**Answer.** Layer width $\sqrt\varepsilon=0.1$.

**Check.** At $x=0.3$, $X=3$, the profile is within $e^{-9/4}=0.105$ of its limit, while at $x=0.03$ the argument $0.3$ leaves it far from saturation.

### Common mistake

Assuming every boundary layer is $O(\varepsilon)$. The width is set by the balance, and a coefficient that vanishes at the boundary changes it.
