# Graphs of Exponential Functions

**Exponential function:** a function of the form a times b to the power x with b positive, growing or decaying by a constant factor over each unit step.

## Shape of the curve

An exponential function with a base greater than one rises ever more steeply as the input grows and flattens toward zero as the input falls, so the horizontal axis is an asymptote on the left and there is no ceiling on the right. It passes through the point where the input is zero at a height equal to the leading coefficient, because any positive base raised to the zero power is one. Every value is positive, so the graph never touches or crosses the horizontal axis.

## The constant factor

The defining feature of an exponential is that equal steps in the input multiply the output by an equal factor. Doubling the base makes the curve steeper, while a base between zero and one turns the rise into a fall and gives decay rather than growth. Evaluating the function is a short exercise in repeated multiplication: raise the base to the exponent and multiply by the coefficient, which is why a table of values is easy to build and the curve easy to sketch.

## Why it grows faster than any power

An exponential eventually overtakes any polynomial, however high its degree, because the repeated multiplication compounds while the power grows only through a fixed number of factors. This is why compound interest, population growth and radioactive decay are modelled exponentially: the change over a step is proportional to the amount present, so the factor repeats. The same fact makes the exponential the natural home of the number whose rate of growth equals its value.

## Theorem (graphs of exponentials and their asymptote)

The graph of $y=a^x$ passes through $(0,1)$ and $(1,a)$, lies entirely above the $x$-axis, and has the $x$-axis as a horizontal asymptote; transformations shift the asymptote with the graph.

## Proof

Positivity gives the upper half-plane, and the limits $a^x\to0$ as $x\to-\infty$ (for $a>1$) and $a^x\to\infty$ as $x\to\infty$ give the asymptote and the unbounded growth. Shifting by $k$ moves every point up by $k$, so the asymptote becomes $y=k$.

## Worked example

**Step 1.** $y=3^x-2$ is $3^x$ shifted down 2.
**Step 2.** The asymptote is $y=-2$.
**Step 3.** The $y$-intercept is $3^0-2=-1$ and the graph crosses the axis where $3^x=2$.

**Answer.** asymptote $y=-2$, intercept $(0,-1)$, zero at $x=\log_3 2\approx0.631$.

**Check.** $3^{0.631}=2.000$, so $y=0$ there, and for large negative $x$, $y\to-2$.

### Common mistake

keeping the asymptote at $y=0$ after a vertical shift.
