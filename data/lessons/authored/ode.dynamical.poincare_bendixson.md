# The Poincare-Bendixson theorem

In the plane a bounded trajectory that stays inside a closed region without a fixed point must approach a closed orbit. The theorem rules out chaos in two dimensions and proves that a limit cycle exists.

## The trapping region

A trapping region is compact and the flow enters it across the boundary and never leaves. The boundary is usually built from nullclines or from a large circle where the field points inward.

## The statement

A non-empty compact limit set of a planar flow that contains no fixed point is a closed orbit. The trajectory starting inside the trapping region therefore spirals onto a periodic solution.

## Consequences and limits

The theorem proves existence without producing a formula, and it fails in three dimensions where a bounded orbit can wander without repeating. That failure is the opening for chaotic attractors.

To check your understanding, construct the boundary, rule out fixed points and state what the theorem does not give.

Poincare-Bendixson is an existence theorem with a topological proof, and its dimensional restriction is as important as its conclusion.

## Theorem (Poincaré–Bendixson)

Let $D$ be a closed bounded subset of the plane containing no equilibrium of a $C^1$ field. If an orbit enters $D$ and stays there, then its $\omega$-limit set is a closed orbit.

## Proof

The $\omega$-limit set is nonempty, compact, connected and invariant. Take $p$ in it and the orbit through $p$; invariance makes the orbit lie in the limit set. If the orbit were not closed, transversality of the flow to a small cross-section would force it to meet that section in a monotone sequence with a limit point, contradicting injectivity of the return map on a section. Hence the orbit closes up.

## Worked example

$x'=x-y-x(x^2+y^2)$, $y'=x+y-y(x^2+y^2)$.

**Step 1.** In polar form $\dot r=r(1-r^2)$, $\dot\theta=1$.

**Step 2.** $\dot r>0$ for $r<1$ and $<0$ for $r>1$, so the annulus $1/2\le r\le3/2$ is trapping and contains no equilibrium (the origin is the only one, outside it).

**Answer.** The circle $r=1$ is a stable limit cycle.

**Check.** At $r=1$, $\dot r=0$ and $\dot\theta=1$, so the circle is invariant and traversed once per $2\pi$.

### Common mistake

Applying the theorem in three dimensions. In $\mathbb R^3$ the limit set can be a torus or a strange attractor; the Lorenz system has non-periodic bounded orbits.
