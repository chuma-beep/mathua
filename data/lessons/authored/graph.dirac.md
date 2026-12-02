# Dirac's theorem

Dirac's theorem turns a minimum-degree condition into a Hamiltonian cycle. Half the vertices is enough, and the bound is tight.

## The threshold

If a graph on \(n\ge 3\) vertices has minimum degree at least \(n/2\), it has a Hamiltonian cycle. The ceiling form \(\lceil n/2\rceil\) is the useful integer statement.

## The edge count

Minimum degree \(\lceil n/2\rceil\) forces at least \(n\lceil n/2\rceil/2\) edges. For even \(n\) that is \(n^2/4\), the same order as the Turán bound for triangles.

## Tightness

Two disjoint cliques of size \(n/2\) have minimum degree \(n/2-1\) and no Hamiltonian cycle. Dirac's bound cannot be lowered, and a complete graph meets it with room to spare.

To check your understanding, state the minimum degree, multiply degree by order and build the two-clique example.

A dense enough graph cannot avoid a cycle through every vertex, and two cliques show the density is necessary.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Dirac's theorem)

If $G$ has $n\ge3$ and minimum degree $\delta\ge n/2$, then $G$ is Hamiltonian; the bound is sharp, since two copies of $K_{n/2}$ sharing one vertex have $\delta=n/2-1$ and no Hamiltonian cycle.

## Proof

Take a longest cycle $C$ and suppose it misses a vertex $v$. Since $C$ is longest, all neighbours of $v$ lie on $C$; the degree condition forces two consecutive vertices of $C$ to be adjacent to $v$ in a pattern that lets $v$ be spliced into $C$, contradicting maximality. A counting argument on the positions of the neighbours supplies the required consecutive pair.

## Worked example

**Step 1.** $n=6$, so $\delta\ge3$.
**Step 2.** The complete bipartite $K_{3,3}$ has $\delta=3$ and is Hamiltonian.
**Step 3.** Two triangles sharing a vertex have $\delta=2<3$ and no Hamiltonian cycle.

**Answer.** $K_{3,3}$ is Hamiltonian and the bowtie is the sharpness example.

**Check.** The bowtie$\\'$s shared vertex is a cut vertex, so no cycle can pass through all five vertices.

### Common mistake

applying Dirac to a bipartite graph with unequal parts; the degree condition still suffices, but the example should not be assumed Hamiltonian by part sizes.
