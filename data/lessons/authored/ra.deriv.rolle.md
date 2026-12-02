# Rolle's theorem

Rolle's theorem guarantees a horizontal tangent between two points of equal height. It is the engine behind the mean value theorem.

## Equal endpoints

Let \(f\) be continuous on \([a,b]\) and differentiable inside, with \(f(a) = f(b)\). Then some \(c\) in \((a,b)\) has \(f'(c) = 0\). The function \(f(t) = t^2 - 4t + 3\) has \(f(0) = f(4) = 3\), and \(f'(t) = 2t - 4\) vanishes at \(c = 2\).

## The interior critical point

The proof takes a maximum or a minimum in the interior. If \(f\) is constant the derivative vanishes everywhere. Otherwise some interior point is extremal, and the derivative there is zero because the difference quotients from the two sides have opposite signs.

## Proving the mean value theorem

Subtract the chord: \(g(t) = f(t) - f(a) - \frac{f(b)-f(a)}{b-a}(t-a)\). Then \(g(a) = g(b) = 0\), so \(g'(c) = 0\) for some \(c\), which gives \(f'(c) = \frac{f(b)-f(a)}{b-a}\). For \(f(t) = t^3\) on \([0,2]\) the slope is 4, and the point is \(c = \sqrt{4/3} \approx 1.155\).

Rolle's theorem is the mean value theorem with the chord flattened, and every application of the mean value theorem runs through it.

## Theorem (Rolle's theorem)

Let $f$ be continuous on $[a,b]$, differentiable on $(a,b)$ and $f(a) = f(b)$. Then there is $c \in (a,b)$ with $f'(c) = 0$.

## Proof

By the extreme value theorem $f$ attains a maximum and a minimum on $[a,b]$. If both are at the endpoints then $f$ is constant, since the endpoint values are equal, and every interior point has $f' = 0$. Otherwise an extremum is attained at some $c \in (a,b)$, and Fermat's theorem gives $f'(c) = 0$ because an interior extremum of a differentiable function has zero derivative.

## Worked example

Apply Rolle to $f(x) = x^2 - 4x + 3$ on $[1,3]$.

**Step 1.** $f$ is a polynomial, hence continuous and differentiable.

**Step 2.** $f(1) = 0 = f(3)$.

**Step 3.** $f'(x) = 2x - 4$ vanishes at $x = 2$.

**Answer.** The point $c = 2$ lies in $(1,3)$ and $f'(2) = 0$.

**Check.** The vertex of the parabola is at $x = 2$, confirming the derivative vanishes there, and $f(2) = -1$ is the minimum.

### Counterexample

Differentiability on the open interval is essential. On $[-1,1]$ the function $f(x) = |x|$ is continuous with $f(-1) = 1 = f(1)$, yet $f'(x) = 1$ for $x > 0$ and $-1$ for $x < 0$, so no interior point has zero derivative. The extremum at $0$ is a corner, and Fermat's theorem needs differentiability at that point.
