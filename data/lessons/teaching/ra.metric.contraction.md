# The Contraction Mapping Principle

**Contraction mapping principle:** a contraction of a complete metric space has exactly one fixed point, and the iterates from any starting point converge to it.

## The statement

A map of a metric space to itself is a contraction when it shrinks every distance by a fixed factor strictly less than one. The contraction mapping principle, also called the Banach fixed point theorem, states that a contraction of a complete metric space has exactly one fixed point, and that the sequence of iterates from any starting point converges to it. The proof shows the iterates form a Cauchy sequence, using completeness for the limit and the contraction to show the iterates get close, then uses the contraction once more to show the limit is the only fixed point.

## Error and rate

The principle is constructive: each iterate is closer to the fixed point, and the distance to the fixed point is bounded by the contraction factor over one minus the factor times the distance between the first two iterates. The bound is a geometric estimate, so the error falls at a fixed rate per step, which is exactly first-order convergence. This is why the principle is not only an existence theorem but also the justification for the fixed-point iteration, a numerical method for solving equations written in the form x equals the map of x.

## Worked: an affine contraction

For the affine map that multiplies by a fraction and adds a constant, the fixed point solves the linear equation obtained by setting the value equal to the map of it. Solving gives the constant divided by one minus the fraction, which is the limit of the iterates from any starting point. The fraction has absolute value below one, so the map contracts, and the explicit formula is the closed form of the geometric error estimate. This is the simplest full instance of the principle.

## Theorem (A contraction has at most one fixed point)

Let $f : X \to X$ satisfy $d(f(x), f(y)) \le q\,d(x,y)$ with $0 \le q < 1$. Then $f$ has at most one fixed point.

## Proof

Suppose $f(x) = x$ and $f(y) = y$. Then $d(x,y) = d(f(x), f(y)) \le q\,d(x,y)$, so $(1 - q)d(x,y) \le 0$. Since $1 - q > 0$ and $d \ge 0$, this forces $d(x,y) = 0$, hence $x = y$.

## Worked example

Show $f(x) = x/2 + 1$ on $\mathbb{R}$ has exactly one fixed point.

**Step 1.** $|f(x) - f(y)| = |x - y|/2$, so $q = 1/2 < 1$.

**Step 2.** A fixed point solves $x = x/2 + 1$, giving $x = 2$.

**Step 3.** Uniqueness follows from the theorem, and existence is visible directly.

**Answer.** The unique fixed point is $x = 2$.

**Check.** Iterating from $x_0 = 0$ gives $0, 1, 1.5, 1.75, 1.875, \ldots$ converging to $2$ with error halving each step.

### Counterexample

The strict inequality $q < 1$ cannot be relaxed to $q \le 1$. The map $f(x) = x + 1$ is nonexpansive with $q = 1$ and has no fixed point at all, while $f(x) = x$ has every point fixed. Both are isometries, and both show that the contraction constant must be bounded away from $1$.
