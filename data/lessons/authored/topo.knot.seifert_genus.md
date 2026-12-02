# The Seifert genus

The Seifert genus is the smallest genus of an orientable surface whose boundary is the knot. It is a knot invariant and a lower bound for the unknotting number.

## Torus knots

The torus knot \(T(p,q)\) has Seifert genus \((p-1)(q-1)/2\). The trefoil, which is \(T(2,3)\), has genus one.

## Connected sums

Seifert genus is additive under connected sum. The sum of two trefoils has genus two.

## The unknot

The unknot bounds a disc and therefore has genus zero. A knot of genus zero is the unknot.

To check your understanding, multiply the shifted parameters, add the genera and read the genus.

Genus measures the simplest orientable surface a knot bounds.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Seifert).** Let $D$ be a diagram of an oriented knot with $c$ crossings and $s$ Seifert
circles. Seifert's algorithm produces a connected orientable surface with one boundary component
and genus
$$g = \frac{c - s + 1}{2}.$$

## Proof

Orient the diagram and smooth every crossing in the orientation-preserving way. The result is $s$
disjoint oriented circles in the plane. Place a disc in space spanning each circle: $s$ discs, so
$\chi = s$ before any identification.

Reconnect the discs along the original crossings with $c$ half-twisted bands, one per crossing,
following the over-under data. Attaching a $1$-handle to a surface multiplies nothing but lowers
the Euler characteristic by $1$, because it adds one $1$-cell and one $0$-cell boundary
identification; after all bands, $\chi = s - c$.

The result is connected (the knot is one component) with one boundary circle, so
$\chi = 2 - 2g - b = 1 - 2g$. Equating, $1 - 2g = s - c$, hence $2g = c - s + 1$.

$\blacksquare$

## Worked example

Apply the algorithm to the standard trefoil diagram.

**Step 1.** The diagram has $c = 3$ crossings.

**Step 2.** Smoothing all three crossings in the oriented way yields $s = 2$ Seifert circles, one
inside the other.

**Step 3.** $g = (3 - 2 + 1)/2 = 1$.

**Step 4.** Check the Euler characteristic directly: two discs ($\chi = 2$) joined by three bands
(each $-1$) give $\chi = -1$, and a genus $1$ surface with one boundary component has
$\chi = 1 - 2 = -1$.

**Answer.** The trefoil bounds a once-punctured torus, so $g(\text{trefoil}) \le 1$, and since the
trefoil is not trivial, $g = 1$.

**Check.** The figure-eight knot has $c = 4$ and $s = 3$, so $g = 1$ as well, consistent with both
knots having degree-$2$ Alexander polynomials and the bound $g \ge \deg \Delta / 2$.

### Counterexample

The surface the algorithm produces need not have minimal genus. Draw the unknot with one kink:
then $c = 1$ and $s = 1$, so the formula gives $g = (1 - 1 + 1)/2 = 1$, but the unknot bounds a
disc and $g(\text{unknot}) = 0$. The formula is an upper bound produced by one diagram, not a
computation of the genus of the knot.
