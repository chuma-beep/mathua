# Direct sums

A direct sum decomposes a space into subspaces that intersect only at zero. Every vector then has a unique decomposition into components.

## Dimension

The dimension of a direct sum is the sum of the dimensions. For two subspaces this holds exactly when their intersection is zero.

## Projections

A direct sum gives projection maps onto its summands. The projections are idempotent and sum to the identity.

## Decomposition

A map that preserves a direct sum acts block diagonally. Splitting a space into invariant summands is therefore the same as block diagonalising the map.

To check your understanding, add the dimensions, build a projection and block diagonalise.

Direct sums are the algebraic form of choosing independent coordinates.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (direct sum criterion)

Subspaces $U,W\subseteq V$ satisfy $V=U\oplus W$ iff $U+W=V$ and $U\cap W=\{0\}$, in which case every $v$ has a unique decomposition $v=u+w$ and $\dim V=\dim U+\dim W$.

## Proof

If $U+W=V$ every vector is a sum; if also $U\cap W=0$ and $u+w=u'+w'$ then $u-u'=w'-w\in U\cap W$, so both sides vanish and the decomposition is unique. Conversely, a unique decomposition forces $U\cap W=0$, because a nonzero $z$ in the intersection would give $0=z+(-z)$ as a second decomposition of the zero vector. Dimensions add because a basis of $U$ together with one of $W$ is a basis of $V$ exactly when the intersection is trivial.

## Worked example

In $\mathbb R^2$ let $U=\mathrm{span}(1,1)$ and $W=\mathrm{span}(1,-1)$.

**Step 1.** $U\cap W=\{0\}$ because $a(1,1)=b(1,-1)$ forces $a=b$ and $a=-b$, so $a=b=0$.

**Step 2.** $1+1=2=\dim\mathbb R^2$, so $U+W=\mathbb R^2$.

**Step 3.** Decompose $(3,1)$: $u=(2,2)$, $w=(1,-1)$.

**Answer.** $\mathbb R^2=U\oplus W$ with $(3,1)=(2,2)+(1,-1)$.

**Check.** $u+w=(3,1)$ and $u\in U$, $w\in W$ by construction.

### Common mistake

Concluding $V=U\oplus W$ from dimension counting alone when the intersection is not trivial: two planes in $\mathbb R^3$ with a common line have dimensions adding to 4 but their sum is still only three-dimensional.
