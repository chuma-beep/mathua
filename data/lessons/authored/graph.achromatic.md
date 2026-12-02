# The achromatic number

The achromatic number is the largest number of colours in a proper colouring where every pair of colours appears on an edge.

## Complete colourings

A complete colouring uses every pair of colour classes on at least one edge. The achromatic number \(\psi(G)\) is the maximum number of colours in a complete colouring.

## The edge requirement

With \(k\) colour classes there are \(\binom{k}{2}\) pairs, and each pair needs a distinct edge. A complete colouring with \(k\) colours therefore needs at least \(\binom{k}{2}\) edges.

## Values

The complete graph \(K_n\) has \(\psi=n\). A path on \(n\) vertices has \(\psi=\lfloor (n+1)/2\rfloor\), and a star has \(\psi=2\). A cycle on \(n\) vertices has \(\psi=\lfloor n/2\rfloor\) for \(n\ge 4\).

To check your understanding, colour properly, count the colour pairs and colour a complete graph.

Complete colourings balance two demands, many classes and an edge for every pair of them.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the achromatic number of a complete colouring)

A complete colouring is a proper colouring in which every pair of colour classes has at least one edge between them. The achromatic number $\psi(G)$ is the largest number of classes in a complete colouring, and $\chi(G)\le\psi(G)\le\Delta(G)+1$.

## Proof

A colouring with $\chi$ classes is complete, since otherwise two classes with no edge between them could be merged, contradicting minimality, so $\psi\ge\chi$. For the upper bound, take a class containing a vertex $v$ of maximum colour index in a greedy order argument: each of the other classes must be adjacent to it, so there are at most $\deg(v)+1\le\Delta+1$ classes.

## Worked example

Compute $\psi(C_5)$.

**Step 1.** Partition into $\{1,3\}$, $\{2,4\}$, $\{5\}$; each class is independent.

**Step 2.** Check completeness: $\{1,3\}$ and $\{2,4\}$ are joined by $1-2$; $\{1,3\}$ and $\{5\}$ by $1-5$; $\{2,4\}$ and $\{5\}$ by $4-5$.

**Step 3.** Four classes are impossible because $\psi\le\Delta+1=3$.

**Answer.** $\psi(C_5)=3$, attained by the partition $\{1,3\},\{2,4\},\{5\}$.

**Check.** Every pair of the three classes has an edge between them, and the bound $\Delta+1=3$ is tight.

### Common mistake

Maximising the number of classes without checking completeness, which would wrongly allow one class per vertex.
