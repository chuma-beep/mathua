# Boundary connected sums

A boundary connected sum glues two surfaces along a disc in their boundary. The operation adds genera and boundary circles, but it subtracts only one from the Euler characteristic.

## Genus

The boundary connected sum of surfaces of genera \(g_1\) and \(g_2\) has genus \(g_1 + g_2\). The gluing disc lies on the boundary, so no interior handle is lost.

## Euler characteristic

One disc is removed from each surface and the two are glued along a single interval, so \(\chi = \chi_1 + \chi_2 - 1\). Compare the closed connected sum, which subtracts two.

## Boundary circles

The boundary connected sum of surfaces with \(b_1\) and \(b_2\) boundary circles has \(b_1 + b_2 - 1\) boundary circles. The two glued arcs become one.

To check your understanding, add the genera, subtract one and add and subtract one.

Boundary connected sum is the natural addition for surfaces with boundary.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Let $M_1$ and $M_2$ be compact surfaces with boundary, and let $M_1 \natural M_2$ be their boundary connected sum, formed by gluing a half-disc in $\partial M_1$ to a half-disc in $\partial M_2$. Then
\[
g = g_1 + g_2, \qquad b = b_1 + b_2 - 1, \qquad \chi = \chi_1 + \chi_2 - 1
\]
in the orientable case, with crosscap numbers adding in the nonorientable case.

## Proof

Removing an open half-disc from the boundary of a surface does not change its Euler characteristic's dependence on boundary circles in the same way as removing an interior disc: the half-disc is a 2-cell whose boundary contains a free interval, so removing it lowers $\chi$ by one half in the cell count and gluing along the interval restores the missing half. The net effect of the pair of removals plus the gluing interval is a decrease of one:
\[
\chi(M_1 \natural M_2) = \chi_1 + \chi_2 - 1.
\]
Each surface loses part of one boundary circle; the gluing interval joins the two partial circles into a single circle, so $b = b_1 + b_2 - 1$. The genus adds because the operation is the connected sum of the surfaces with the gluing region pushed to the boundary, and every handle of each summand survives. Consistency with $\chi = 2 - 2g - b$: substituting gives $2 - 2(g_1+g_2) - (b_1+b_2-1) = \chi_1 + \chi_2 - 1$, so the two descriptions agree.

## Worked example

Glue two pairs of pants along a boundary disc.

**Step 1.** Each has $g = 0$, $b = 3$, $\chi = -1$.

**Step 2.** Genus adds: $g = 0$. Boundary circles: $b = 3 + 3 - 1 = 5$.

**Step 3.** Euler characteristic: $\chi = -1 - 1 - 1 = -3$, and the formula $2 - 0 - 5 = -3$ agrees.

**Answer.** The result is a genus-0 surface with five boundary circles, a sphere with five holes.

**Check.** A disc is the identity: gluing a disc ($\chi = 1$, $b = 1$) to the pair of pants gives $\chi = -1 + 1 - 1 = -1$ and $b = 1 + 3 - 1 = 3$, recovering the original surface.

### Counterexample

Boundary connected sum is not the same as connected sum. Gluing two pairs of pants in the interior after removing discs would give $\chi = -1 - 1 - 2 = -4$ and $b = 6$, a surface with two more boundary circles. Confusing the two operations misstates both the genus and the number of boundary components.
