# Goodman's formula

Goodman's formula counts the monochromatic triangles in a two-colouring of the edges from the degree sequence alone.

## The formula

For a graph with degrees \(d_i\), the number of monochromatic triangles in the two-colouring where one colour is the graph and the other its complement is \(\binom{n}{3}-\frac12\sum_i d_i(n-1-d_i)\).

## The two-colour split

At a vertex \(i\), the \(d_i\) edges of the graph and the \(n-1-d_i\) edges of the complement form \(d_i(n-1-d_i)\) mixed pairs. Each non-monochromatic triangle is counted twice this way.

## The lower bound

Every two-colouring of \(K_6\) contains a monochromatic triangle, and Goodman's formula gives the exact count once the degrees are known. A regular graph minimises the mixed pairs and therefore maximises the monochromatic ones.

To check your understanding, count all triangles, split the edges at a vertex and evaluate the formula on a degree list.

Counting mixed pairs at each vertex and subtracting from all triangles gives the monochromatic count exactly.

## Theorem (Goodman's bound)

Every graph on $n$ vertices contains at least $\frac{m(4m-n^2)}{3n}$ monochromatic triangles in any two-colouring of its edges, and every 2-colouring of $K_n$ has at least $n(n-1)(n-5)/24$ monochromatic triangles.

## Proof

Count pairs of edges sharing a vertex and having the same colour: at a vertex of degree $d$ with red degree $r$; the number of same-coloured pairs is $\binom r2+\binom{d-r}2\ge d(d-2)/4$ by convexity, and each monochromatic triangle is counted three times. Summing and using $\sum d=2m$ gives the first bound, and substituting $m=\binom n2$ gives the second.

## Worked example

**Step 1.** For $n=6$, the bound is $6\cdot5\cdot1/24=1.25$.
**Step 2.** So every 2-colouring of $K_6$ has at least two monochromatic triangles.
**Step 3.** A colouring with exactly two exists, so the bound is sharp in order.

**Answer.** At least two monochromatic triangles in every 2-colouring of $K_6$.

**Check.** The red $C_5$ plus blue $C_5$ colouring of $K_5$ has no monochromatic triangle, consistent with the bound $5\cdot4\cdot0/24=0$.

### Common mistake

assuming a random colouring minimises monochromatic triangles; the extremal colouring is structured, not random.
