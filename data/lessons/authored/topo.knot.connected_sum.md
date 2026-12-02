# Connected sums of knots

The connected sum cuts a small arc from each knot and joins the four endpoints. Additive invariants turn the operation into arithmetic.

## Crossing numbers

Crossing numbers add under connected sum. The sum of the trefoil and the figure-eight has crossing number seven.

## Genera

Seifert genera add under connected sum. Two trefoils have genus two.

## Alexander polynomials

Alexander polynomials multiply under connected sum. Their degrees therefore add, because the leading terms multiply.

To check your understanding, add the crossing numbers, add the genera and multiply the polynomials.

Connected sum is the addition of the knot monoid.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For oriented knots $K_1, K_2$ the connected sum satisfies
$$\Delta_{K_1 \# K_2}(t) = \Delta_{K_1}(t)\,\Delta_{K_2}(t), \qquad g(K_1 \# K_2) \le g(K_1) + g(K_2).$$

## Proof

*Polynomial.* Take minimal genus Seifert surfaces $\Sigma_1, \Sigma_2$ with Seifert matrices
$V_1, V_2$. The connected sum is obtained by removing a small disc from each surface and joining the
two boundary circles by a band. Choosing bases that avoid the band, the Seifert form of the sum is
block diagonal,
$$V = \begin{pmatrix} V_1 & 0 \\ 0 & V_2 \end{pmatrix}.$$
The Alexander polynomial is $\det(V - tV^{\mathsf T})$ by the Seifert matrix formula, and the
determinant of a block diagonal matrix is the product of the block determinants, giving
$\Delta_{K_1}\Delta_{K_2}$.

*Genus.* The band sum of $\Sigma_1$ and $\Sigma_2$ is an orientable surface with one boundary
component bounding $K_1 \# K_2$, of genus $g_1 + g_2$, so the minimal genus is at most that sum.
$\blacksquare$

## Worked example

Compute the invariants of $T \# T$, where $T$ is the trefoil.

**Step 1.** $\Delta_T = t^2 - t + 1$.

**Step 2.** Square it: $(t^2 - t + 1)^2 = t^4 - 2t^3 + 3t^2 - 2t + 1$.

**Step 3.** Evaluate at $1$: $1 - 2 + 3 - 2 + 1 = 1$, a unit as required.

**Step 4.** Genus: $1 + 1 = 2$, so $\deg \Delta = 4 = 2g$, consistent.

**Answer.** $\Delta_{T\#T} = t^4 - 2t^3 + 3t^2 - 2t + 1$ and $g(T\#T) = 2$.

**Check.** The crossing number of a connected sum is additive, $3 + 3 = 6$, so a $6$-crossing
diagram exists, and the Seifert algorithm on its reduced alternating diagram gives
$(6 - s + 1)/2$ with $s = 3$, that is $g = 2$, matching the additivity of genus.

### Counterexample

For links the sum depends on more than the two pieces. Joining two oriented components by a band
can be done in two ways whose results differ: take two copies of the positively oriented Hopf
link; a band that respects the orientations gives the $(2,4)$ torus link, while a band that reverses
one component gives a non-orientable band sum and a different link. For knots the band is forced,
which is why the theorem is stated for knots.
