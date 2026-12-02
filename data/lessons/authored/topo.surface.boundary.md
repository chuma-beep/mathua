# Surfaces with boundary

A surface with boundary has a boundary consisting of circles. The Euler characteristic, the genus and the number of boundary circles satisfy one linear relation.

## The relation

For a connected orientable surface of genus \(g\) with \(b\) boundary circles, \(\chi = 2 - 2g - b\). The closed surface is the case \(b = 0\).

## Recovering the boundary

Given the genus and the Euler characteristic, \(b = 2 - 2g - \chi\). A genus-one surface with \(\chi = -1\) has three boundary circles.

## Small examples

The disc has genus zero, one boundary circle and \(\chi = 1\). The annulus has genus zero, two boundary circles and \(\chi = 0\). The pair of pants has three boundary circles and \(\chi = -1\).

To check your understanding, subtract twice the genus, solve for the boundary count and compute the disc.

Boundary circles are the third coordinate of the surface classification.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Let $M$ be a compact connected surface of genus $g$ with $b \geq 0$ boundary circles. If $M$ is orientable,
\[
\chi(M) = 2 - 2g - b,
\]
and if $M$ is nonorientable with crosscap number $k$,
\[
\chi(M) = 2 - k - b.
\]

## Proof

Cap each boundary circle with a closed disc. Gluing a disc along a circle adds one 2-cell and no vertices or edges, so it raises $\chi$ by one; doing it $b$ times gives the closed surface $\overline{M}$ with $\chi(\overline{M}) = \chi(M) + b$. The closed surface is orientable or not exactly as $M$ is, with the same genus or crosscap number, so $\chi(\overline{M}) = 2 - 2g$ or $2 - k$. Rearranging gives the two formulas.

## Worked example

The pair of pants: a sphere with three open discs removed.

**Step 1.** $g = 0$, $b = 3$, so $\chi = 2 - 0 - 3 = -1$.

**Step 2.** Verify by cells: take a hexagon and pair three alternating edges to form the three boundary circles. Then $V = 1$, $E = 3$, $F = 1$, giving $1 - 3 + 1 = -1$.

**Step 3.** Check the doubling formula: gluing two pairs of pants along all three boundary circles gives a closed orientable surface with $\chi = 2 \cdot (-1) = -2$, hence genus $2$.

**Answer.** $\chi(\text{pair of pants}) = -1$, and its double is the genus-2 surface.

**Check.** The annulus has $g = 0$, $b = 2$, so $\chi = 0$; as $S^1 \times [0,1]$ it indeed has vanishing Euler characteristic.

### Counterexample

A surface with boundary is not determined by $\chi$ and $b$ alone when orientability is dropped: $\chi = -1$ with $b = 1$ arises both from the twice-punctured torus ($g = 1$) and from the Klein bottle with one disc removed ($k = 2$). The formulas give the same number for different surfaces, so classification still needs orientability.
