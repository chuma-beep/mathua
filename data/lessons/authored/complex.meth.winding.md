# Winding numbers

The winding number counts signed turns of a closed curve about a point.

## Definition

The winding number is the net change in argument along the curve divided by \(2\pi\).

## Multiple turns

Traversing the same circle twice gives winding number two, and reversing the orientation gives minus one.

## Orientation

Counterclockwise turns count positive and clockwise turns negative, so the sign records direction.

To check your understanding, track the argument, count the turns and reverse the curve.

A winding number is an integer because a closed argument change is a multiple of a full turn.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (winding number as an integral)

For a closed piecewise smooth curve $\gamma$ and $a \notin \gamma$,
$$n(\gamma,a) = \frac{1}{2\pi i}\oint_\gamma \frac{dz}{z-a}$$
is an integer, is constant on each connected component of $\mathbb{C}\setminus\gamma$, and is $0$ on the unbounded component.

## Proof

Write $g(s) = \int_0^s \frac{\gamma'(t)}{\gamma(t)-a}dt$ for $s\in[0,1]$. Then $\dfrac{d}{ds}\left(e^{-g(s)}(\gamma(s)-a)\right) = e^{-g}\left(\gamma' - g'(\gamma - a)\right) = 0$, so $e^{g(s)} = \dfrac{\gamma(s)-a}{\gamma(0)-a}$ and at $s=1$, since $\gamma(1)=\gamma(0)$, $e^{g(1)} = 1$. Hence $g(1) \in 2\pi i\mathbb{Z}$ and $n = g(1)/(2\pi i) \in \mathbb{Z}$. As a function of $a$ the integral is continuous on $\mathbb{C}\setminus\gamma$, and a continuous integer-valued function is locally constant. For $|a|$ larger than the whole curve, $1/(z-a)$ is analytic on and inside a disc containing $\gamma$, so the integral is $0$.

## Worked example

Let $\gamma(t) = 2e^{2\pi i t}$, $t \in [0,1]$, the circle of radius $2$ traversed once anticlockwise. Compute $n(\gamma,1)$ and $n(\gamma,3)$.

**Step 1.** For $a = 1$: $\oint_\gamma \dfrac{dz}{z-1} = 2\pi i\,n = 2\pi i\cdot 1$ because $1$ lies inside the circle.

**Step 2.** Direct computation: $z - 1$ has one zero inside, so by the argument principle the integral is $2\pi i$.

**Step 3.** For $a = 3$: $3$ lies outside, so the integrand is analytic inside and $n = 0$.

**Answer.** $n(\gamma,1) = 1$, $n(\gamma,3) = 0$.

**Check.** Reversing the orientation, $\gamma(t) = 2e^{-2\pi i t}$, gives $n = -1$: the integral changes sign because $dz$ does.

### Common mistake

Forgetting orientation. The same circle traversed clockwise has winding number $-1$, and the formula returns $-2\pi i$, not $2\pi i$.
