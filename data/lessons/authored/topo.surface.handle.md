# Handle decompositions

A handle decomposition builds a surface by attaching handles of index zero, one and two. The counts of handles are read directly from the genus and the number of boundary circles.

## Handle counts

A closed orientable surface of genus \(g\) has one 0-handle, \(2g\) 1-handles and one 2-handle. The total is \(2g + 2\), which matches the Euler characteristic after cancellation.

## Boundary

Each boundary circle is created by omitting a 2-handle or by attaching a 1-handle between two boundary components. A surface of genus \(g\) with \(b\) boundary circles has \(b\) fewer 2-handles than its closed completion.

## Reading the genus

The number of 1-handles equals twice the genus for an orientable surface without boundary. A single 1-handle attached with a twist produces a Möbius band and changes orientability rather than genus.

To check your understanding, count the 1-handles, relate boundary circles to omitted handles and halve the 1-handle count.

Handles turn the classification into arithmetic on three small counts.

## Theorem

**Theorem.** Attaching a handle to a surface lowers the Euler characteristic by two. Consequently the closed orientable surface of genus $g$ is the sphere with $g$ handles and has
\[
\chi = 2 - 2g.
\]

## Proof

Attaching a handle means removing two open discs from the surface and gluing in a cylinder $S^1 \times [0,1]$ along the two boundary circles that result.

**Step 1.** Removing one open disc lowers the Euler characteristic by one, because the disc is a 2-cell with no other cells; removing two lowers it by two.

**Step 2.** The cylinder is homotopy equivalent to a circle, so $\chi(\text{cylinder}) = 0$.

**Step 3.** The intersection of the punctured surface and the cylinder is two disjoint circles, and $\chi$ of each is zero, so the intersection contributes nothing to the inclusion–exclusion formula
\[
\chi(A \cup B) = \chi(A) + \chi(B) - \chi(A \cap B).
\]

Combining, $\chi_{\text{new}} = (\chi - 2) + 0 - 0 = \chi - 2$. A handle raises the genus by one, and the genus formula $2 - 2g$ drops by two, which is the same statement.

## Worked example

Build the torus from the sphere with one handle.

**Step 1.** $\chi(S^2) = 2$.

**Step 2.** Remove two open discs: $\chi = 0$.

**Step 3.** Glue in a cylinder along the two new circles, contributing $0$.

**Answer.** The result is $\mathbb{T}^2$ with $g = 1$ and $\chi = 2 - 2 = 0$.

**Check.** The genus formula $2 - 2 \cdot 1 = 0$ agrees, and the 7-vertex triangulation gives $7 - 21 + 14 = 0$.

### Counterexample

A handle attached with a twist is not a handle. If the tube is glued so that the two attaching circles are matched with opposite orientation, the result is a Möbius band, a crosscap, which lowers $\chi$ by one and destroys orientability instead of adding a handle. The distinction is visible in the boundary orientation: a handle preserves it around the tube, a crosscap reverses it.
