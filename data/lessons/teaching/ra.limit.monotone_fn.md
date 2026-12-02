# Monotone Functions

**Monotone function:** an increasing or decreasing function on an interval; its discontinuities, if any, are jumps, and there are at most countably many of them.

## One-sided limits exist

A monotone function on an interval has both one-sided limits at every interior point, and they exist as finite numbers or as extended values. An increasing function has a left limit equal to the supremum of the values on the left and a right limit equal to the infimum of the values on the right, and the left limit never exceeds the value, which never exceeds the right limit. This is why a monotone function can fail to be continuous only by jumping over a gap, never by oscillating or by escaping without order.

## Countably many jumps

Each jump of a monotone function straddles a gap in the values, and the gap contains a rational number. Assigning to each jump a distinct rational number pairs the jumps with a subset of the rationals, so there can be only countably many of them. The jumps may still be dense, as they are for a monotone function that is constant on each rational and jumps at every rational, so countably many is a real restriction but not a strong one. Uncountably many discontinuities are impossible for a monotone function.

## Integrability and the left limit

Because its discontinuities are jumps, a monotone function on a closed bounded interval is Riemann integrable: the set of discontinuities has measure zero. Its left limit at a point, when the function increases up to that point, is the supremum of the values on the interval to the left, which need not equal the value at the point. And a monotone function maps a closed bounded interval onto an interval whose endpoints are the one-sided values, which is the monotone version of the intermediate value property.

## Theorem (Monotone functions have countably many discontinuities)

A monotone function $f : \mathbb{R} \to \mathbb{R}$ has at most countably many points of discontinuity, and every discontinuity is a jump.

## Proof

Assume $f$ nondecreasing. At each $x$ the one-sided limits $f(x^-) = \sup_{t < x} f(t)$ and $f(x^+) = \inf_{t > x} f(t)$ exist, and $f$ is continuous at $x$ exactly when $f(x^-) = f(x) = f(x^+)$. Assign to each discontinuity $x$ a rational $q(x)$ with $f(x^-) < q(x) < f(x^+)$. Distinct discontinuities receive distinct rationals, because for $x < y$ we have $f(x^+) \le f(y^-)$, so the intervals $(f(x^-), f(x^+))$ are disjoint. An injection into $\mathbb{Q}$ makes the set countable.

## Worked example

Count the discontinuities of the floor function on $[0,5]$.

**Step 1.** $\lfloor x \rfloor$ is nondecreasing.

**Step 2.** At each integer $n \in \{1,2,3,4\}$ the left limit is $n-1$ and the right limit is $n$.

**Step 3.** Between integers the function is constant, hence continuous.

**Answer.** There are four discontinuities, all jumps of size $1$, and a jump of size $1$ at $0$ and at $5$ depending on convention at the endpoints.

**Check.** The rationals $n - 1/2$ separate the intervals $(n-1, n)$, confirming the injection used in the proof.

### Counterexample

Without monotonicity the count can be uncountable. The indicator of the rationals is discontinuous at every point of $\mathbb{R}$, so the discontinuity set has cardinality continuum. Monotonicity is what forces the jumps to be ordered and therefore separable by rationals.
