# One-to-one functions

A one-to-one function gives a different output for every input. The horizontal-line test turns that definition into a geometric check.

## The horizontal-line test

A function is one-to-one when every horizontal line meets its graph at most once. A line that meets the graph twice gives two inputs with the same output. Linear and cubic functions with nonzero leading terms pass the test while even powers fail it.

## Finite tables

A finite table is one-to-one exactly when its output column has no repeated value. Compare the listed outputs directly rather than inferring a shape from a graph. Four distinct outputs give four distinct inputs.

## Restricting the domain

A function that fails the horizontal-line test can become one-to-one after restricting its domain. A quadratic restricted to a nonnegative interval is increasing there. The restricted function then has an inverse.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

## Theorem (monotone functions are one-to-one)

If $f$ is strictly increasing on an interval, then $f$ is one-to-one there; likewise for strictly decreasing. The converse fails: a one-to-one function need not be monotone on the whole interval. Graphically, $f$ is one-to-one exactly when every horizontal line meets its graph at most once.

## Proof

Suppose $x_1\neq x_2$ with $x_1<x_2$. Strict increase gives $f(x_1)<f(x_2)$, so the outputs differ; hence distinct inputs have distinct outputs and $f$ is one-to-one. A horizontal line at height $y$ meets the graph once for each input with $f(x)=y$, so "at most once for every $y$" is exactly injectivity.

## Worked example

Show that $f(x)=x^{3}+x$ is one-to-one, and that $g(x)=x^{2}$ is not.

**Step 1.** For $f$, take $x_1<x_2$ and subtract: $f(x_2)-f(x_1)=(x_2-x_1)(x_2^{2}+x_1x_2+x_1^{2}+1)$.

**Step 2.** The quadratic factor is $\bigl(x_2+\tfrac{x_1}{2}\bigr)^{2}+\tfrac{3}{4}x_1^{2}+1>0$, so the difference is the product of a positive number and a positive number.

**Step 3.** Hence $f(x_2)>f(x_1)$ whenever $x_2>x_1$: $f$ is strictly increasing, so one-to-one.

**Step 4.** For $g$, use $g(2)=g(-2)=4$ with $2\neq -2$.

**Answer.** $f$ is one-to-one on $\mathbb{R}$; $g$ is not one-to-one on $\mathbb{R}$, though it is on $[0,\infty)$.

**Check.** The horizontal line $y=4$ meets $g$ twice and meets $f$ once, since $x^{3}+x=4$ has the single real root near $1.38$.

### Common mistake

Concluding "not one-to-one" from a graph that turns around, or "one-to-one" from a graph that only appears to rise. A restricted domain can make a non-injective function injective, and monotonicity must hold on the whole stated domain, not on a convenient piece.
