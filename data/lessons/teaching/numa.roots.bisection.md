# The Bisection Method

**Bisection:** repeatedly halve an interval that contains a sign change of the function, keeping the half whose endpoints still bracket a root.

## Halving a bracket

If a continuous function has opposite signs at two points, it has a root between them. Evaluating the midpoint decides which half still brackets a root, and the interval is replaced by that half. Each step halves the uncertainty in the location of the root, so the width falls by a factor of two every time.

## Worked: counting the steps

Starting from an interval of width eight, each bisection halves the width. To bring the width down to one half, the ratio is sixteen, and the base-two logarithm of sixteen is four, so four steps suffice. In general the number of steps is the smallest integer at least as large as the logarithm base two of the starting width divided by the tolerance.

## Strengths and limits

Bisection always converges when the initial bracket is valid, and its error bound is known in advance. It uses only the sign of the function, so it needs no derivative and cannot diverge. Its price is speed: it discards the size of the function values, so it converges linearly and slowly compared with methods that use them.

## Theorem (bisection error halves each step)

Bisecting a bracket $[a,b]$ with $f(a)f(b)<0$ gives after $n$ steps an interval of length $(b-a)/2^n$ containing a root, so $n\ge\log_2\bigl((b-a)/\varepsilon\bigr)$ steps guarantee absolute error $\varepsilon$.

## Proof

Each step keeps the half whose endpoints have opposite signs, and that half contains a root by the intermediate value theorem. Its length is exactly half the previous length, so after $n$ steps the length is $(b-a)2^{-n}$; choosing $n$ with that below $2\varepsilon$ bounds the midpoint error by $\varepsilon$.

## Worked example

Find the root of $x^3-x-2$ in $(1,2)$ to $10^{-2}$.
**Step 1.** Need $\log_2(1/0.02)=5.64$, so 6 steps.
**Step 2.** $f(1.5)=-0.125$, $f(1.75)=1.609$, bracket $(1.5,1.75)$.
**Step 3.** Continuing: $f(1.625)=0.666$, bracket $(1.5,1.625)$; $f(1.5625)=0.252$, bracket $(1.5,1.5625)$; the midpoint estimate is $1.52$ to two decimals.

**Answer.** root $\approx1.52$, six bisections for two decimals.

**Check.** $1.5214^3-1.5214-2=0.0003$, and the true root is $1.52138$.

### Common mistake

Stopping when the interval is small but reporting the endpoint rather than the midpoint, which doubles the error.
