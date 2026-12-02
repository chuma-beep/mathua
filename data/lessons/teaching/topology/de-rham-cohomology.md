# De Rham Cohomology

De Rham cohomology detects holes with calculus: integrate differential forms
over cycles and ask which integrals are forced by topology rather than by the
choice of form. On a smooth manifold \(M\), a \(k\)-form \(\omega\) assigns to
each point an alternating \(k\)-linear map on tangent vectors; the exterior
derivative \(d: \Omega^k \to \Omega^{k+1}\) extends gradient, curl, and
divergence to all degrees with the golden rule \(d^2 = 0\).

## Closed Forms and Exact Forms

A form is **closed** if \(d\omega = 0\) and **exact** if \(\omega = d\eta\) for
some \(\eta\). Every exact form is closed (\(d^2 = 0\)), but the converse fails
exactly where the manifold has holes. The **Poincaré lemma** says the converse
holds locally: on any contractible open set (a ball, all of
\(\mathbb{R}^n\)), every closed form is exact.

## A Hole You Can Integrate

The angular form \(d\theta = (-y\,dx + x\,dy)/(x^2+y^2)\) on
\(\mathbb{R}^2 \setminus \{0\}\) is closed but not exact: its integral over the
unit circle is \(2\pi\), while the integral of any exact form over a closed
loop is 0 by Stokes' theorem. The puncture is what makes the difference.

## Cohomology Groups

The **\(k\)-th de Rham group** is
\(H^k_{dR}(M) = \{\text{closed } k\text{-forms}\} / \{\text{exact } k\text{-forms}\}\),
closed forms modulo the trivial ones.
\(H^0_{dR}(M) \cong \mathbb{R}^c\) where \(c\) is the number of connected
components (closed 0-forms are locally constant functions). For the circle,
\([d\theta]\) generates \(H^1_{dR}(S^1) \cong \mathbb{R}\): one independent
hole, measured by winding-number integrals. De Rham's theorem identifies these
groups with singular cohomology over \(\mathbb{R}\), so calculus sees the same
holes as combinatorics.

## Theorem

**Theorem (de Rham).** Let \(M\) be a smooth manifold. Then the de Rham cohomology \(H^k_{\mathrm{dR}}(M)\) of closed \(k\)-forms modulo exact ones is naturally isomorphic to the singular cohomology \(H^k(M;\mathbb{R})\), and integration of forms over smooth singular chains induces the pairing.

A supporting result is the Poincare lemma: on a contractible open set, every closed \(k\)-form with \(k \ge 1\) is exact.

## Proof

The proof runs through a double complex. Smooth singular cochains refine to forms by integrating: a \(k\)-form \(\omega\) assigns to a smooth singular \(k\)-simplex \(\sigma\) the number \(\int_\sigma \omega\). Stokes' theorem, \(\int_{\partial c}\omega = \int_c d\omega\), says precisely that this assignment is a chain map from forms to cochains, so it induces a map on cohomology. The Poincare lemma supplies the local acyclicity needed for the Mayer-Vietoris and sheaf-theoretic argument: the de Rham complex is a resolution of the constant sheaf \(\underline{\mathbb{R}}\), hence computes the same sheaf cohomology as singular cohomology with real coefficients. The resulting map is an isomorphism on contractible sets and respects the Mayer-Vietoris sequences of both sides, so it is an isomorphism for all manifolds by induction over a good cover.

## Worked example

Compute \(H^1_{\mathrm{dR}}(S^1)\). The form \(d\theta\) is well defined on \(S^1\) as the restriction of the \(1\)-form \(-y\,dx + x\,dy\) from \(\mathbb{R}^2\), and it is closed because every \(1\)-form on a one-dimensional manifold is.

**Step 1.** If \(d\theta = df\) for a smooth \(f : S^1 \to \mathbb{R}\), then \(\int_{S^1} d\theta = f(1) - f(1) = 0\) by the fundamental theorem, since the circle has no boundary.

**Step 2.** But \(\int_{S^1} d\theta = 2\pi \neq 0\).

**Answer.** \(d\theta\) is closed and not exact, so it represents a nonzero class; and every closed \(1\)-form on \(S^1\) is \(c\,d\theta + dg\), giving \(H^1_{\mathrm{dR}}(S^1) \cong \mathbb{R}\).

**Check.** \(H^1(S^1;\mathbb{R}) \cong \mathbb{R}\) by the theorem, so the dimensions agree.

### Counterexample

On the punctured plane the same form is again closed but not exact, and this shows the role of the puncture: on all of \(\mathbb{R}^2\) the Poincare lemma applies and every closed form is exact. Let
\[
\omega = \frac{-y\,dx + x\,dy}{x^2 + y^2} \quad \text{on } \mathbb{R}^2 \setminus \{0\}.
\]
A direct computation gives \(d\omega = 0\), yet integrating over the unit circle parameterised by \((\cos t, \sin t)\) gives \(\int \omega = \int_0^{2\pi} dt = 2\pi \neq 0\), so \(\omega\) is not exact. Any alleged potential would have to be a continuous argument function \(\theta\), and no continuous single-valued argument exists on the punctured plane.
