# Continuity and Its Algebra

**Continuity:** a function is continuous at a point when its limit there equals its value there, and continuous on a set when it is continuous at every point of the set.

## The definition

A function is continuous at a point when the limit of the function as its input approaches the point exists, is finite, and equals the value of the function at the point. Continuity on a set means continuity at every point of the set. The definition can be read in terms of epsilon and delta without the punctured condition: a small change in the input produces a small change in the output. Discontinuities come in kinds, from removable jumps to raising the value at one point while the limit stays fixed.

## The algebra of continuity

Continuity is preserved by the usual operations. If two functions are continuous at a point then their sum, difference and product are continuous there, and their quotient is continuous there provided the denominator does not vanish. The composition of continuous functions is continuous, because a small change in the inner output produces a small change in the outer value. These rules are proved by transferring the algebra of limits through the sequential criterion, and they assemble the continuity of any expression built from continuous parts.

## Elementary functions

Polynomials are continuous everywhere because they are built from the identity and constants by sums and products. Rational functions are continuous wherever their denominators do not vanish, so their discontinuities sit exactly at the zeros of the denominator. The exponential is continuous on the whole line, and the logarithm on the positive reals, while the trigonometric functions are continuous where they are defined. Recognising an elementary function as continuous on an interval is the usual first step before quoting a theorem that needs continuity there.

## Theorem (Sequential criterion for continuity)

A function $f : X \to Y$ between metric spaces is continuous at $a$ if and only if $x_n \to a$ implies $f(x_n) \to f(a)$.

## Proof

Suppose $f$ is continuous at $a$ and $x_n \to a$. Given $\varepsilon > 0$ choose $\delta > 0$ with $d(x,a) < \delta \Rightarrow d(f(x), f(a)) < \varepsilon$; for $n$ large $d(x_n, a) < \delta$, so $d(f(x_n), f(a)) < \varepsilon$. Conversely suppose continuity fails: there is $\varepsilon > 0$ such that every $\delta$ admits $x$ with $d(x,a) < \delta$ but $d(f(x), f(a)) \ge \varepsilon$. Taking $\delta = 1/n$ produces $x_n \to a$ with $f(x_n)$ not converging to $f(a)$.

## Worked example

Show $f(x) = x^2$ is continuous at $2$ by the sequential criterion.

**Step 1.** Let $x_n \to 2$.

**Step 2.** Then $x_n^2 - 4 = (x_n - 2)(x_n + 2)$.

**Step 3.** Since $(x_n)$ converges it is bounded, say $|x_n| \le 3$; then $|x_n^2 - 4| \le 5|x_n - 2| \to 0$.

**Answer.** $f(x_n) \to 4 = f(2)$, so $f$ is continuous at $2$.

**Check.** The direct epsilon-delta route with $\delta = \min(1, \varepsilon/5)$ gives the same constant $5$ for $|x| \le 3$.

### Counterexample

The criterion fails if the function is not continuous, and it identifies the obstruction. Let $f = 1$ on the rationals and $0$ on the irrationals, and take rationals $q_n \to 0$. Then $f(q_n) = 1$ for all $n$ while $f(0) = 1$, so this alone does not expose the failure; take instead irrationals $x_n \to 0$, where $f(x_n) = 0 \to 0 \ne 1 = f(0)$. Two sequences with the same limit and different image limits prove discontinuity.
