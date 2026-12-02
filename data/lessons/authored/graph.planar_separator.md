# Planar separators

Every planar graph has a small set of vertices whose removal splits it into two parts of comparable size.

## The separator theorem

A planar graph on \(n\) vertices has a separator of at most \(2\sqrt{2n}\) vertices whose removal leaves components of at most \(2n/3\) vertices each. The bound is the Lipton-Tarjan theorem.

## Consequences

The separator theorem gives divide-and-conquer algorithms for planar graphs with \(O(\sqrt n)\) overhead per level. It also implies that planar graphs have treewidth \(O(\sqrt n)\).

## Grids

The square grid has a separator of size about \(\sqrt n\), so the square-root order is tight. A long path has a separator of size one, which shows the bound is not always attained.

To check your understanding, state the separator size, divide and recurse and separate a grid.

Planarity limits how much a graph can resist being cut in half.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the planar separator theorem)

Every planar graph on $n$ vertices has a set $S$ of at most $2\sqrt{2n}$ vertices whose removal leaves components of size at most $2n/3$; consequently planar graphs admit divide-and-conquer algorithms in subquadratic time for many problems.

## Proof

Take a breadth-first layering from an arbitrary root and find a layer of size at most $\sqrt{2n}$; such a layer exists because the layers partition the vertices and there are at most $\sqrt{2n}$ layers before the sizes would force a large one. Split the BFS tree into subtrees of size at most $2n/3$ and take the boundary vertices between them, which number at most $2\sqrt{2n}$ by the planar edge bound.

## Worked example

**Step 1.** A $\sqrt n\times\sqrt n$ grid has $n$ vertices.
**Step 2.** A middle row of $\sqrt n$ vertices splits it into two halves of about $n/2$.
**Step 3.** The separator size $\sqrt n$ is below $2\sqrt{2n}$ for $n\ge8$.

**Answer.** Separator $\sqrt n$ against the bound $2\sqrt{2n}\approx2.83\sqrt n$.

**Check.** Removing the middle row leaves two grids of $\frac{\sqrt n}{2}\sqrt n=n/2$ vertices each, below $2n/3$.

### Common mistake

expecting the separator to be a single vertex or a small constant; the bound grows like $\sqrt n$.
