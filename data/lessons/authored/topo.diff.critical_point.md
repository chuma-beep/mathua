# Critical points of smooth functions

A critical point is where the derivative vanishes. For a Morse function the Hessian is nondegenerate, and each critical point carries an index.

## The index

The index of a nondegenerate critical point is the number of negative Hessian eigenvalues. A local maximum in dimension \(n\) has index \(n\).

## Height on the sphere

The height function on the round sphere has exactly two critical points, a maximum and a minimum. Both are nondegenerate, so the function is Morse.

## Morse data

The number of critical points of index \(k\) is written \(m_k\). For the height function on \(S^n\), \(m_0 = m_n = 1\) and every other count is zero.

To check your understanding, count negative eigenvalues, count the critical points and read the index counts.

Critical points carry an index that matches the homology.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Let $f \colon U \to \mathbb{R}$ be smooth on an open $U \subset \mathbb{R}^n$ and let $p$ be a critical point with nondegenerate Hessian, $\det H_f(p) \ne 0$. Then $p$ is an isolated critical point.

## Proof

Nondegeneracy means the Hessian is an invertible symmetric matrix, so the map $x \mapsto \nabla f(x)$ has invertible derivative $H_f(p)$ at $p$. The inverse function theorem then gives a neighbourhood of $p$ on which $\nabla f$ is a bijection onto a neighbourhood of $\nabla f(p) = 0$, hence $\nabla f(x) \ne 0$ for $x \ne p$ near $p$. Isolatedness follows.

## Worked example

$f(x,y) = x^2 - y^2$ at the origin.

**Step 1.** $\nabla f = (2x, -2y)$ vanishes only at $(0,0)$.

**Step 2.** $H_f = \operatorname{diag}(2, -2)$ has determinant $-4 \ne 0$.

**Answer.** The origin is a nondegenerate saddle and is the only critical point of $f$.

**Check.** Along $y = 0$ the function is $x^2$, increasing away from $0$; along $x = 0$ it is $-y^2$, decreasing away; the two behaviours confirm a saddle, not an extremum.

### Counterexample

For $f(x,y) = x^2 y^2$ the gradient is $(2xy^2, 2x^2y)$, which vanishes on both coordinate axes, an entire cross of critical points. The Hessian at the origin is the zero matrix, so the critical point is degenerate and the theorem says nothing; degeneracy genuinely permits a non-isolated critical set. The function is nonnegative with a flat minimum along both axes.
