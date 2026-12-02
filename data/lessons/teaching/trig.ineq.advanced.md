# Trigonometric Inequalities on an Interval

**Trigonometric inequality:** an inequality between trigonometric expressions, solved by finding the intervals of one period where it holds and then repeating or restricting them.

## Solving on one period

An inequality in a trigonometric function is solved by marking the angles where the two sides are equal and then testing one point in each interval between them. On one period the equality points cut the circle into arcs, and the sign of the difference is constant on each arc. Testing a single convenient angle in each arc decides the whole arc, which is why the equality points must be found first even though they are not themselves solutions of a strict inequality.

## Reading the arcs

A sine greater than one half holds between thirty and one hundred fifty degrees in the first period, an interval that straddles ninety. A cosine less than zero holds between ninety and two hundred seventy degrees, the half turn centred on one hundred eighty. A tangent at least one holds from forty-five degrees up to, but not including, ninety, and again one period later. Each interval is read from the unit circle rather than from a graph alone.

## Extending and restricting

On the whole line, each interval is repeated by whole periods, which produces infinitely many intervals and is usually written with an integer in the endpoints. On a stated interval, the repeated intervals are intersected with it, and only the pieces inside survive. The answer is written as a union of intervals, and the endpoints are open or closed according to whether the inequality is strict and whether the function is defined there.

## Theorem (Inequalities from monotonicity and convexity)

Inequalities such as $\sin x \le x$ for $x \ge 0$ and $\cos x \ge 1 - x^2/2$ are proved by monotonicity of a difference function, not by evaluating at sample points.

## Proof

For $\sin x \le x$, let $f(x) = x - \sin x$, so $f(0) = 0$ and $f'(x) = 1 - \cos x \ge 0$. Hence $f$ is nondecreasing on $[0,\infty)$ and nonnegative there. For the cosine bound, let $g(x) = \cos x - 1 + x^2/2$, with $g(0) = g'(0) = 0$ and $g''(x) = 1 - \cos x \ge 0$, so $g'$ increases from $0$ and $g$ increases from $0$.

## Worked example

Show $\sin x \ge x - x^3/6$ for $x \ge 0$.

**Step 1.** Let $h(x) = \sin x - x + x^3/6$, so $h(0) = 0$.

**Step 2.** $h'(x) = \cos x - 1 + x^2/2$, which is nonnegative by the previous bound.

**Step 3.** Hence $h$ is nondecreasing and nonnegative.

**Answer.** The inequality holds for all $x \ge 0$.

**Check.** At $x = 1$ both sides are about $0.8415$ and $0.8333$, and the difference is positive as required.

### Counterexample

An inequality can hold on one side of the origin and fail on the other, so the domain matters. The statement $\sin x \le x$ is true for $x \ge 0$ but false for $x < 0$, where $x$ is negative and the sine is less negative than $x$ only near the ends of each period. The monotonicity proof used the sign of the derivative, which depends on the interval.
