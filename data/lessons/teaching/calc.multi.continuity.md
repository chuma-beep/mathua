# Continuity of Functions of Several Variables

## Continuity at a Point

A function of two variables is continuous at a point when its limit there equals its value there. The definition is the same as in one variable, but the limit must agree along every path that approaches the point. Checking only the \(x\)-axis and the \(y\)-axis is not enough, because a function can behave differently along a diagonal or a curve.

Polynomials in \(x\) and \(y\) are continuous everywhere. Sums, products and compositions of continuous functions are continuous wherever they are defined. A rational function is continuous except where its denominator vanishes, and a square root is continuous where its argument is nonnegative.

## Paths and Limits

To show that a limit does not exist, find two paths that give different values. A useful family is the straight lines \(y=mx\), because the limit along such a line often depends on the slope \(m\). If the result changes with \(m\), the original limit cannot exist.

For the function \((x^2-y^2)/(x^2+y^2)\), the limit along \(y=mx\) is \((1-m^2)/(1+m^2)\). Along the \(x\)-axis the value is one, along the line \(y=x\) it is zero, and along \(y=2x\) it is negative three fifths. These different values prove that the function has no limit at the origin.

## Continuous Functions

A function built from continuous pieces is continuous on its domain. The composition of continuous functions is continuous, and a continuous function on a closed bounded region attains a maximum and a minimum. These facts are the multivariable versions of the extreme value theorem.

Continuity is a local property, so a function can be continuous at some points and discontinuous at others. When a formula is undefined at a point but has a limit there, the function can sometimes be extended by defining the missing value to equal the limit. That extension is continuous only when the limit is the same along every path.

## Theorem (sequential characterisation and the bounded-factor test)

A function $f:\mathbb{R}^n\to\mathbb{R}$ is continuous at $a$ if and only if $f(x_k)\to f(a)$ for every sequence $x_k\to a$. Consequently, if $f(x)=g(x)h(x)$ with $g$ bounded near $a$ and $h(x)\to0$, then $f(x)\to0$ and $f$ is continuous at $a$ once $f(a)$ is set to $0$.

## Proof

If $f$ is continuous at $a$ and $x_k\to a$, then for every $\epsilon>0$ there is $\delta>0$ with $|x-a|<\delta\Rightarrow|f(x)-f(a)|<\epsilon$; eventually $|x_k-a|<\delta$, so $|f(x_k)-f(a)|<\epsilon$. Conversely, if $f$ were not continuous there would be an $\epsilon>0$ such that every $\delta=1/k$ admits $x_k$ with $|x_k-a|<1/k$ and $|f(x_k)-f(a)|\ge\epsilon$, a sequence converging to $a$ whose images do not converge to $f(a)$, contradicting the hypothesis. For the product: $|g(x)h(x)|\le M|h(x)|\to0$.

## Worked example

Let $f(x,y)=\dfrac{x^2y}{x^2+y^2}$ for $(x,y)\neq(0,0)$ and $f(0,0)=0$.

**Step 1.** Bound the numerator: $x^2\le x^2+y^2$, so $\left|\dfrac{x^2y}{x^2+y^2}\right|\le|y|$.

**Step 2.** As $(x,y)\to(0,0)$ we have $|y|\to0$, so $f\to0=f(0,0)$.

**Step 3.** Every path therefore gives limit $0$: along $y=x$ the value is $x^3/(2x^2)=x/2\to0$, and along $x=0$ it is $0$.

**Answer.** $f$ is continuous at the origin.

**Check.** Take $x=y=10^{-3}$: $f=10^{-9}/(2\cdot10^{-6})=5\cdot10^{-4}$, which is below $|y|=10^{-3}$ as the bound requires.

### Common mistake

Assuming that identical limits along the axes and along $y=x$ prove continuity. Those three paths are evidence only; a proof needs a bound or the sequential criterion, and $g(x,y)=xy/(x^2+y^2)$ shows why, since it equals $0$ on both axes yet $\tfrac12$ on $y=x$.
