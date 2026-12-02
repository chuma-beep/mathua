# The cycloid

A cycloid is traced by a point on a rolling circle. Its parametric equations combine a linear motion with a rotation.

## The cycloid equations

For a circle of radius a rolling along the x-axis, x is a times t minus sine t and y is a times one minus cosine t. The parameter t is the rolling angle. One arch corresponds to t from zero to 2 pi.

## Maximum height

The cosine term ranges from minus one to one. The height y therefore ranges from zero to 2a. The maximum occurs at t equal to pi.

## Period

The horizontal distance between successive arches is 2 pi a. The vertical period is zero because the curve stays above the axis. The arch repeats after a full rotation.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (cycloid arc length and area)

A circle of radius $r$ rolling along a line traces one arch with
$$x=r(t-\sin t),\quad y=r(1-\cos t),\qquad 0\le t\le2\pi,$$
whose arch has length $8r$ and encloses area $3\pi r^2$.

## Proof

Differentiate: $x'=r(1-\cos t)$, $y'=r\sin t$, so the speed is $r\sqrt{2-2\cos t}=2r\sin(t/2)$ using $1-\cos t=2\sin^2(t/2)$. Integrating over $[0,2\pi]$ gives $8r$. The area integral $\int y\,dx$ gives $3\pi r^2$ after the same half-angle substitution.

## Worked example

Take $r=1$.

**Step 1.** Arc length: $8(1)=8$.

**Step 2.** Area: $3\pi\approx9.425$.

**Step 3.** Sanity: the rolling circle's circumference is $2\pi\approx6.28$, and one arch is longer because it rises and falls.

**Answer.** Length $8$, area $3\pi$.

**Check.** At $t=\pi$ the point is $(\pi,2)$ and at $t=2\pi$ it is $(2\pi,0)$, so the arch spans $2\pi$ horizontally, matching one full rotation.

### Common mistake

Using the circle's circumference as the arch length ignores the vertical motion; the arch is $8r$, not $2\pi r$.
