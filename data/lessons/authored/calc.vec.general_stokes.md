# Generalized Stokes' theorem

Generalized Stokes' theorem says the integral of a form over a boundary equals the integral of its exterior derivative over the interior. It contains Green's theorem, the divergence theorem and the classical Stokes theorem as special cases.

## Boundary orientation

An oriented manifold induces an orientation on its boundary. The boundary orientation is chosen so that the interior lies to the left of the boundary direction. Reversing the orientation of the manifold reverses the boundary integral.

## Evaluating on a square

For a one-form on a square, the boundary integral is the sum of the four edge integrals with their induced directions. The exterior derivative is a two-form whose coefficient is a single function. Integrating that coefficient over the square gives the same number.

## Why it generalizes

Green's theorem applies the statement to a planar region. The divergence theorem applies it to a solid and a two-form. The classical Stokes theorem applies it to a surface and a one-form. The generalized form is the single identity behind all three.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (general Stokes theorem)

Let $M$ be a compact oriented smooth $n$-manifold with boundary, and let $\omega$ be a smooth $(n-1)$-form on $M$. Then

$$\int_M d\omega = \int_{\partial M} \omega,$$

where $\partial M$ carries the induced boundary orientation (outward normal first).

## Proof sketch

Choose a partition of unity subordinate to a cover by coordinate charts, so it suffices to prove the statement for a form supported in one chart, which identifies with a half-space $\{x_n \ge 0\}$ or with $\mathbb{R}^n$. Write $\omega = \sum_{j=1}^{n} f_j\, dx^1 \wedge \cdots \wedge \widehat{dx^j} \wedge \cdots \wedge dx^n$. Each summand's exterior derivative is $\pm \partial_j f_j\, dx^1\wedge\cdots\wedge dx^n$. Integrate over the half-space with Fubini: for $j < n$ the inner integral is over a full line, so the fundamental theorem of calculus gives zero. For $j = n$ the inner integral runs over $x_n \ge 0$ and produces $-f_n(x', 0)$ (with the sign from the orientation), which is exactly the boundary integral of the only surviving term. Summing over the partition of unity gives the result.

## Worked example

Let $D$ be the closed unit disc with counterclockwise boundary and $\omega = x\, dy$.

**Step 1.** Compute $d\omega = dx \wedge dy$, so $\int_D d\omega = \mathrm{area}(D) = \pi$.

**Step 2.** Parametrise $\partial D$ by $\gamma(t) = (\cos t, \sin t)$, $0 \le t \le 2\pi$, so $dy = \cos t\, dt$ and $x = \cos t$.

**Step 3.** Integrate: $\int_0^{2\pi} \cos^2 t \, dt = \pi$.

**Answer.** Both sides equal $\pi$.

**Check.** On the annulus $1 \le r \le 2$ the same form gives $\int d\omega = 3\pi$; the outer circle contributes $4\pi$ and the inner circle, traversed clockwise for the induced orientation, contributes $-\pi$, total $3\pi$.

### Common mistake

Using the counterclockwise orientation on an inner boundary. For a region with a hole the induced orientation traverses the inner boundary clockwise; using counterclockwise there turns a correct $3\pi$ into $5\pi$.
