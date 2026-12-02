# Convex functions

A convex function lies below every chord joining two of its points. The condition is local in form yet global in consequence.

## The chord condition

For \(x < y\) and \(0 < \lambda < 1\), convexity says \(f(\lambda x + (1-\lambda)y) \le \lambda f(x) + (1-\lambda) f(y)\). For \(f(t) = t^2\) with \(x = 0\) and \(y = 2\) at the midpoint, the left side is 1 and the right side is 2. The parabola sits under its chord.

## Derivatives and monotonicity

A differentiable convex function has an increasing derivative. For \(t^2\) the derivative \(2t\) increases everywhere. The tangent at any point lies below the graph, so \(f(y) \ge f(x) + f'(x)(y-x)\). At \(x = 1\) this reads \(y^2 \ge 1 + 2(y-1)\), which is \((y-1)^2 \ge 0\).

## Jensen's inequality

Averaging the chord condition gives \(f\) of a weighted mean at most the weighted mean of the values. With weights \(1/4\) and \(3/4\) on 1 and 3, the mean is 2.5, and \(6.25 \le 7\). The inequality is the working form of convexity in probability and in optimization.

Convexity is a comparison between a function and its chords, and that comparison yields both monotone derivatives and Jensen's inequality.

## Theorem (Second derivative test for convexity)

Let $f$ be twice differentiable on an interval $I$. Then $f$ is convex on $I$ if and only if $f'' \ge 0$ on $I$.

## Proof

If $f'' \ge 0$ then $f'$ is nondecreasing. For $x < y$ and $t \in [0,1]$, apply the mean value theorem twice to compare $f$ at the convex combination with the chord: the difference $f(ty + (1-t)x) - (tf(y) + (1-t)f(x))$ has a derivative in $x$ equal to $f'(z) - f'(w)$ with $z \le w$, hence is nonpositive, which is the convexity inequality. Conversely, if $f$ is convex then for $h > 0$ the difference quotients satisfy $\frac{f(x) - f(x-h)}{h} \le \frac{f(x+h) - f(x)}{h}$, so $f'$ is nondecreasing and $f'' \ge 0$ where it exists.

## Worked example

Check convexity of $f(x) = x^2 - 2x$ and locate its minimum.

**Step 1.** $f''(x) = 2 > 0$, so $f$ is convex on $\mathbb{R}$.

**Step 2.** $f'(x) = 2x - 2$ vanishes at $x = 1$.

**Step 3.** Convexity makes the critical point a global minimum.

**Answer.** $f$ is convex with minimum $f(1) = -1$.

**Check.** $f(0) = 0$ and $f(2) = 0$, both above $-1$, and the chord between them lies at height $0$ above the vertex, as convexity requires.

### Counterexample

Positive slope is not convexity. The function $f(x) = x^3$ is increasing on $\mathbb{R}$ yet $f''(x) = 6x$ is negative for $x < 0$, and it fails the convexity inequality there: with $x = -1$ and $y = 1$ the midpoint value $f(0) = 0$ is above the chord midpoint $0$, so that case is inconclusive, but with $x = -1$ and $y = 0$ the midpoint $f(-1/2) = -1/8$ against the chord value $-1/2$ shows the failure, since $-1/8 > -1/2$.
