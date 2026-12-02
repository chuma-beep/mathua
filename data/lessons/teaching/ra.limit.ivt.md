# The Intermediate Value Theorem

**Intermediate value theorem:** a continuous function on a closed bounded interval takes every value between its endpoint values, so if the endpoints straddle a target there is a point where the function equals it.

## The statement

If a function is continuous on the closed interval from a to b, and y is any number between the values of the function at a and at b, then there is a point of the interval where the function equals y. In particular, if the two endpoint values have opposite signs, the function has a root in the interval. Continuity is essential: a function that jumps over the target value at a single point can have endpoint values straddling the target with no point where it is attained.

## Proof by bisection

Suppose the function is below the target at the left end and above it at the right. Halve the interval; whichever half still has the function below at its left end and above at its right end is kept, and the other discarded. This produces nested closed bounded intervals of halving length. Their common point is the only candidate, and continuity there forces the value to equal the target, since the left endpoints have values below the target and the right endpoints have values above it and both kinds of endpoint converge to the common point.

## Consequences

The theorem is a root-finding and fixed-point theorem in disguise. It shows that every odd-degree polynomial has a real root, that a continuous function mapping an interval into itself has a fixed point when the endpoints are ordered suitably, and that the continuous image of an interval is again an interval. Its limitation is that it proves existence without locating the point, which is why the bisection method is run afterwards to approximate the root to a desired tolerance.

## Theorem (Intermediate value theorem)

Let $f : [a,b] \to \mathbb{R}$ be continuous with $f(a) < \gamma < f(b)$. Then there is $c \in (a,b)$ with $f(c) = \gamma$.

## Proof

Let $S = \{x \in [a,b] : f(x) \le \gamma\}$, which is nonempty since $a \in S$ and bounded above by $b$, so $c = \sup S$ exists. By continuity $f(c) \le \gamma$: take $x_n \in S$ with $x_n \to c$, then $f(x_n) \le \gamma$ and $f(c) = \lim f(x_n) \le \gamma$. If $f(c) < \gamma$ then by continuity $f > \gamma$ is impossible nearby but $f(c + 1/n) > \gamma$ for large $n$ would contradict $c$ being an upper bound; precisely, continuity at $c$ gives a neighbourhood on which $f < \gamma$, which would place points above $c$ in $S$. Hence $f(c) = \gamma$.

## Worked example

Show $x^3 + x - 1 = 0$ has a root in $(0,1)$.

**Step 1.** $f(0) = -1 < 0$ and $f(1) = 1 > 0$.

**Step 2.** $f$ is continuous and $0$ lies between the endpoint values.

**Step 3.** The theorem gives $c \in (0,1)$ with $f(c) = 0$.

**Answer.** A root exists, numerically $c \approx 0.6823$.

**Check.** $f(0.6823) = 0.3176 + 0.6823 - 1 = -0.0001$, and $f(0.6824)$ is positive, so the root is squeezed as claimed.

### Counterexample

Continuity is essential. On $[0,1]$ let $f = 0$ for $x < 1/2$ and $f = 1$ for $x \ge 1/2$. Then $f(0) = 0 < 1/2 < 1 = f(1)$ but no point has value $1/2$. The supremum argument fails at the last step because $f$ has no continuity at $c$ to force the value.
