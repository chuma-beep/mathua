# Sylvester's law of inertia

Over the real numbers a quadratic form has a signature: the numbers of positive, negative and zero squares in any diagonal form. The first two counts are invariant.

## Inertia

The inertia is the triple of positive, negative and zero counts. Sylvester's law says every diagonalising change of basis gives the same triple.

## Signature

The signature is the positive count minus the negative count. Together with the rank it determines the inertia.

## Definiteness

A form is positive definite when the negative and zero counts both vanish. It is indefinite when both positive and negative counts are nonzero.

To check your understanding, count positive squares, subtract the counts and test positive definiteness.

Inertia is the complete real invariant of a symmetric bilinear form up to change of basis.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Sylvester's law of inertia)

Every real quadratic form is equivalent by an invertible change of coordinates to $x_1^2+\cdots+x_p^2-x_{p+1}^2-\cdots-x_{p+q}^2$, and the triple $(p,q,z)$ is independent of the diagonalisation, with $p+q$ the rank and $z$ the nullity.

## Proof

Existence follows from completing squares (or the spectral theorem, taking $p$ and $q$ as the counts of positive and negative eigenvalues). For uniqueness, suppose two diagonal forms with $p$ and $p'$ positive entries are equivalent. The positive-definite subspace of dimension $p$ for the first form and the non-positive subspace of dimension $n-p'$ for the second intersect nontrivially whenever $p+n-p'>n$, that is $p>p'$, and a nonzero vector there would be both positive and non-positive. Hence $p\le p'$ and by symmetry $p=p'$; the negative counts follow from the rank.

## Worked example

Take $q=\mathrm{diag}(1,1,-1)$ on $\mathbb R^3$.

**Step 1.** $p=2$, $q=1$, $z=0$.

**Step 2.** Signature $(2,1,0)$, rank 3, nondegenerate.

**Step 3.** Equivalently $2x^2-y^2$ has the same inertia.

**Answer.** Inertia $(2,1,0)$.

**Check.** The determinant is $-1\neq0$, consistent with $z=0$.

### Common mistake

Believing the number of positive coefficients can be changed by an invertible substitution; Sylvester's law says the counts are invariant even though the coefficients are not.
