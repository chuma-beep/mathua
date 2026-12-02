# Symmetry tests for polar graphs

Polar graphs can have symmetry about the polar axis, the vertical axis or the pole. Substitution tests detect each kind.

## Three symmetry tests

Replace theta by minus theta for polar-axis symmetry. Replace r by minus r for symmetry about the pole. Replace theta by pi minus theta for symmetry about the vertical axis.

## Substitution

Apply one replacement and simplify. If the equation is unchanged, the graph has that symmetry. A failed test does not prove the absence of symmetry because another representation may pass.

## Graphing consequences

A symmetry reduces the amount of curve that must be plotted. It also explains repeated petals and mirrored branches. The tests are a guide rather than a complete classification.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (symmetry tests in polar form)

The curve $r=f(\theta)$ is symmetric about the polar axis when $f(-\theta)=f(\theta)$ or $f(\theta+\pi)=-f(\theta)$, about $\theta=\pi/2$ when $f(\pi-\theta)=f(\theta)$, and about the pole when $f(\theta+\pi)=f(\theta)$ or $f(-\theta)=-f(\theta)$.

## Proof

A point $(r,\theta)$ and its mirror across the polar axis is $(r,-\theta)$, which equals $(-r,\pi-\theta)$; the two alternative criteria are the same point in the two conventions for negative $r$. The other axes follow from the corresponding angle substitutions, and each test is sufficient because it verifies the mirror of every point lies on the curve.

## Worked example

Test $r=2\cos\theta$.

**Step 1.** Polar axis: $f(-\theta)=2\cos\theta=f(\theta)$, so symmetric about the axis.

**Step 2.** Pole test: $f(\theta+\pi)=-2\cos\theta=-f(\theta)$, so also symmetric about the pole.

**Step 3.** Vertical axis: $f(\pi-\theta)=-2\cos\theta\neq f(\theta)$, and indeed the circle $(x-1)^2+y^2=1$ is not symmetric about $x=0$.

**Answer.** Symmetric about the polar axis and about the pole, not about the vertical axis.

**Check.** The circle's centre $(1,0)$ lies on the axis, so exactly the first and third symmetries are expected.

### Common mistake

Concluding asymmetry because a test fails. The cardioid $r=1+\cos\theta$ fails the $f(-\theta)$ test only because the test is sufficient, not necessary; $f$ is even in $\theta$, so it is symmetric.
