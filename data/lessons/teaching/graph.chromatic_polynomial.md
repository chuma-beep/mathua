# The Chromatic Polynomial

**Chromatic polynomial:** For a graph $G$, the function $P(G,k)$ counts the proper colorings of $G$ with $k$ colors. It is a polynomial in $k$, and its value at a positive integer is the number of colorings with that many colors.

## Counting colorings as a polynomial

Color the vertices one at a time. The number of choices at each step depends on how many already-colored neighbours the vertex has, so the count is a product of terms like $k - j$. The result is a polynomial, and the chromatic number is the smallest positive $k$ for which it is nonzero.

## Worked: paths, cycles and complete graphs

1. A path on $n$ vertices has $P(P_n,k) = k(k-1)^{n-1}$: pick the first color freely and each later vertex avoids its predecessor's color.
2. A cycle has $P(C_n,k) = (k-1)^n + (-1)^n(k-1)$.
3. The complete graph has $P(K_n,k) = k(k-1)\cdots(k-n+1)$, the falling factorial.
4. A tree on $n$ vertices has the same polynomial as $P_n$.

For example, $P(P_4,3) = 3 \cdot 2^3 = 24$, and $P(C_4,3) = 2^4 + 2 = 18$.

## Evaluating and factoring

The chromatic polynomial satisfies deletion-contraction: $P(G,k) = P(G-e,k) - P(G/e,k)$ for a non-loop edge $e$, where $G/e$ contracts $e$. It also factors over the blocks of the graph, because colorings of separate blocks combine independently. Its degree is the number of vertices and its leading coefficient is 1.

## Theorem (the chromatic polynomial and deletion-contraction)

The number of proper colourings of $G$ with $k$ colours is a polynomial $P(G,k)$ of degree $|V(G)|$. For any edge $e$, $P(G,k)=P(G-e,k)-P(G/e,k)$, where $G/e$ contracts $e$.

## Proof

Order the colourings of $G-e$ by whether the two ends of $e$ receive the same colour. If they differ, the colouring is a proper colouring of $G$. If they agree, the colouring corresponds bijectively to a proper colouring of the contraction $G/e$, because the merged vertex inherits that common colour and all other incidences are unchanged. Hence $P(G-e,k)=P(G,k)+P(G/e,k)$, which rearranges to the stated identity. Induction on the number of edges reduces every graph to edgeless graphs, where $P=k^{|V|}$, so $P$ is a polynomial of the stated degree.

## Worked example

Compute $P(C_4,k)$ by deleting and contracting one edge.

**Step 1.** $C_4-e$ is the path $P_4$, and a path on $n$ vertices has $k(k-1)^{n-1}$ colourings, so $P(P_4,k)=k(k-1)^3$.

**Step 2.** $C_4/e$ is the triangle $C_3$, with $P(C_3,k)=k(k-1)(k-2)$.

**Step 3.** Subtract: $P(C_4,k)=k(k-1)^3-k(k-1)(k-2)=k(k-1)\left[(k-1)^2-(k-2)\right]=k(k-1)(k^2-3k+3)$.

**Step 4.** Expanded, this is $k^4-4k^3+6k^2-3k$.

**Answer.** $P(C_4,k)=(k-1)^4+(k-1)=k^4-4k^3+6k^2-3k$.

**Check.** At $k=2$: $16-32+24-6=2$, and a 4-cycle indeed has exactly two proper 2-colourings, the two alternating patterns.

### Common mistake

Reading the contraction as deleting a vertex instead of merging the two ends of the edge, which double counts and gives the wrong polynomial.
