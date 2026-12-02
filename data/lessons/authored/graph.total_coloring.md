# Total coloring

Total colouring colours vertices and edges together so that every two incident or adjacent elements differ.

## The definition

A total colouring assigns colours to \(V\cup E\). Two vertices joined by an edge, two edges sharing a vertex and a vertex with an incident edge must all receive different colours.

## The lower bound

At a vertex of maximum degree \(\Delta\), the vertex and its \(\Delta\) incident edges form a clique of size \(\Delta+1\) in the conflict graph. Hence the total chromatic number is at least \(\Delta+1\).

## Values

The complete graph \(K_n\) has total chromatic number \(n\) for odd \(n\) and \(n+1\) for even \(n\ge 4\). A path on at least three vertices needs three colours, and a cycle needs three or four according to its length.

To check your understanding, colour vertices and edges, build the conflict clique and colour a complete graph.

Vertices and edges compete for colours, and the maximum degree sets the floor.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (total chromatic number)

A total colouring colours the vertices and the edges so that adjacent or incident objects differ. The total chromatic number $\chi''(G)$ satisfies $\Delta+1\le\chi''(G)\le\Delta+2$ conjecturally always, and $\chi''(K_n)=n$ for odd $n$, $\chi''(K_n)=n+1$ for even $n$.

## Proof

A vertex of maximum degree has $\Delta$ incident edges plus itself, all pairwise adjacent in the total graph, so $\Delta+1$ colours are necessary; the upper bound $\Delta+2$ is the total colouring conjecture, proved for complete graphs by direct construction. For odd $n$, colour the vertices with $n$ colours and the edge $ij$ with the third colour of the triple, which differs from both endpoints; for even $n$ this pairing leaves an edge without a free colour, so one more colour is needed.

## Worked example

Total-colour $K_4$.

**Step 1.** There are 4 vertices and 6 edges, and $\Delta=3$, so at least 4 colours are needed.

**Step 2.** With 4 colours, the vertices use all four colours and each edge must take a colour different from both of its endpoints, so each edge is forced to one of the other two colours; the three edges of a perfect matching then demand the same pair, which has only two colours for three edges.

**Step 3.** Five colours suffice, so $\chi''(K_4)=5=n+1$.

**Answer.** $\chi''(K_4)=5$, matching the even-$n$ formula $n+1$.

**Check.** For $K_3$ instead: 3 vertices and 3 edges, $\chi''=3=n$, matching the odd formula, with edge $ij$ coloured by the third vertex colour.

### Common mistake

Colouring edges and vertices independently; the incidence condition couples them, which is why $\Delta+1$ colours can fail.
