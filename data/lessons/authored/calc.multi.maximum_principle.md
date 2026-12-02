# The maximum principle

A nonconstant harmonic function attains its maximum and minimum on the boundary of its domain. An interior maximum forces the function to be constant.

## Boundary maximum

The maximum of a harmonic function on a closed disk is attained on the boundary circle. The same statement holds for the minimum. This is the maximum principle.

## Interior maximum test

If a harmonic function attains its maximum at an interior point, it must be constant on the connected domain. A nonconstant harmonic function cannot have an interior peak.

## The constant case

A constant function attains its maximum everywhere. It is the only harmonic function that can have an interior maximum. The boundary value and the interior value agree.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (strong maximum principle)

Let $u$ be harmonic and non-constant on a connected domain $\Omega$. Then $u$ attains no maximum and no minimum in the interior of $\Omega$; on a bounded domain with boundary, $\max_{\bar\Omega} u$ is attained on $\partial\Omega$ only.

## Proof

Suppose $u$ has an interior maximum at $a$, and let $M = u(a)$. Since $u$ is not constant, some point $b$ of a small disc $B(a,r) \subset \Omega$ has $u(b) < M$. Continuity gives a whole small neighbourhood of $b$ on which $u \le M - \epsilon$. Averaging over the circle of radius $r$ therefore gives a value strictly below $M$, contradicting the mean value property. The same argument applied to $-u$ rules out an interior minimum. $\square$

## Worked example

Let $u(x,y) = x$ on the unit disc $\Omega = \{x^2 + y^2 < 1\}$.

**Step 1.** Check harmonicity: $u_{xx} = u_{yy} = 0$.

**Step 2.** Look for an interior critical point: $\nabla u = (1,0)$, which never vanishes, so there is none.

**Step 3.** Look at the supremum on the closed disc: $\sup u = 1$, approached only as $x \to 1$, that is at the boundary point $(1,0)$.

**Answer.** The maximum is $1$ and is attained on $\partial\Omega$, not inside it.

**Check.** For any $\epsilon > 0$ the level set $x = 1 - \epsilon$ is an interior arc, and $u$ is not constant there, consistent with the interior values all lying below $1$.

### Common mistake

The principle concerns harmonic functions. For $u = x^2 + y^2$ the maximum on the unit disc is at the boundary but the minimum $0$ is at the centre, because $\Delta u = 4 \neq 0$. Applying the principle to such a function produces a false conclusion.
