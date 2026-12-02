# Skein relations

A skein relation computes an invariant by comparing three diagrams that differ at one crossing. The Alexander, Jones and HOMFLY polynomials each satisfy their own relation.

## The three diagrams

A skein relation involves three links: a positive crossing, a negative crossing and the smoothed diagram. Each relation therefore has three terms.

## The normalization

The unknot is assigned the value one. Every computation starts from the unknot and applies the relation one crossing at a time.

## The crossing count

A diagram with \(n\) crossings needs \(n\) applications of the relation. Each application reduces the crossing number by one in two of the three diagrams.

To check your understanding, count the diagrams, assign the unknot value and count the applications.

Skein relations turn a diagram into a recurrence.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Conway skein).** There is a unique invariant $\nabla$ of oriented links taking values in
$\mathbb{Z}[z]$ with
$$\nabla(\text{unknot}) = 1, \qquad \nabla(L_+) - \nabla(L_-) = z\,\nabla(L_0),$$
where $L_+, L_-, L_0$ are diagrams identical outside a disc and inside it differ by a positive
crossing, a negative crossing and the oriented smoothing. Setting $z = t^{1/2} - t^{-1/2}$ in
$\nabla$ and clearing the normalisation gives the Alexander polynomial.

## Proof

Existence is the Alexander polynomial's theory. For uniqueness, induct on the number of crossings
of a diagram $D$. If $D$ has no crossings, it is a disjoint union of $k$ circles, and the skein
relation applied to a crossing-free diagram forces $\nabla = 0^k$ normalised as $0$ for $k \ge 2$
and $1$ for $k = 1$.

For $c \ge 1$, pick a crossing. The relation determines $\nabla(D)$ from $\nabla(L_-)$ and
$\nabla(L_0)$, and both have fewer crossings than $D$: changing a crossing alters no crossing
count, but the smoothing removes exactly one. Applying the relation and then recursing terminates
because each recursion strictly lowers the crossing number. Hence at most one invariant satisfies
the axioms. $\blacksquare$

## Worked example

Compute $\nabla$ of the trefoil and read off $\Delta$.

**Step 1.** Pick a crossing of the trefoil. Switching it gives the unknot, so $\nabla(L_-) = 1$.

**Step 2.** Smoothing that same crossing gives the Hopf link. For the Hopf link, switching a crossing
gives the two-component unlink ($\nabla = 0$) and smoothing gives the unknot ($\nabla = 1$), so
$\nabla(\text{Hopf}) = z$.

**Step 3.** The relation gives $\nabla(\text{trefoil}) = \nabla(\text{unknot}) + z\cdot\nabla(\text{Hopf}) = 1 + z^2$.

**Step 4.** Substitute $z^2 = (t^{1/2}-t^{-1/2})^2 = t - 2 + t^{-1}$: $\nabla = t - 1 + t^{-1}$.
Multiply by $t$ to clear negative powers: $t^2 - t + 1$.

**Answer.** $\Delta_{\text{trefoil}}(t) = t^2 - t + 1$.

**Check.** $\Delta(1) = 1$, and the value agrees with the determinant computed from the Seifert
matrix $\begin{pmatrix}-1&1\\0&-1\end{pmatrix}$ by a different route.

### Counterexample

The skein relation alone cannot distinguish links with the same polynomial. Every split link has
$\nabla = 0$, and so do many non-split links, so a vanishing polynomial is not evidence of
splitting. The relation computes an invariant; it does not decide knot type.
